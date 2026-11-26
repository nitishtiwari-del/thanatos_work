//! Ported from `tests/test_syntax/blocks/test_headers.py`.

use super::super::support::{check, Case};

// TestHashHeaders

#[test]
fn hash_headers_escaped_hash() {
    check(Case {
        source: "### H3 \\###",
        expected: "<h3>H3 #</h3>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_followed_by_p() {
    check(Case {
        source: "# This is an H1\nFollowed by a Paragraph with no blank line.",
        expected: "<h1>This is an H1</h1>\n<p>Followed by a Paragraph with no blank line.</p>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_gt6_closed() {
    check(Case {
        source: "####### This is an H6 #######",
        expected: "<h6># This is an H6</h6>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_gt6_closed_mismatch() {
    check(Case {
        source: "####### This is an H6 ##################",
        expected: "<h6># This is an H6</h6>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_gt6_closed_missing_space() {
    check(Case {
        source: "#######This is an H6#######",
        expected: "<h6>#This is an H6</h6>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_gt6_closed_trailing_space() {
    check(Case {
        source: "####### This is an H6 ####### ",
        expected: "<h6># This is an H6 #######</h6>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_gt6_open() {
    check(Case {
        source: "####### This is an H6",
        expected: "<h6># This is an H6</h6>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_gt6_open_missing_space() {
    check(Case {
        source: "#######This is an H6",
        expected: "<h6>#This is an H6</h6>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_gt6_open_trailing_space() {
    check(Case {
        source: "####### This is an H6 ",
        expected: "<h6># This is an H6</h6>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h1_closed() {
    check(Case {
        source: "# This is an H1 #",
        expected: "<h1>This is an H1</h1>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h1_closed_mismatch() {
    check(Case {
        source: "# This is an H1 ##",
        expected: "<h1>This is an H1</h1>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h1_closed_missing_space() {
    check(Case {
        source: "#This is an H1#",
        expected: "<h1>This is an H1</h1>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h1_closed_trailing_space() {
    check(Case {
        source: "# This is an H1 # ",
        expected: "<h1>This is an H1 #</h1>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h1_followed_by_p() {
    check(Case {
        source: "# This is an H1\nFollowed by a Paragraph with no blank line.",
        expected: "<h1>This is an H1</h1>\n<p>Followed by a Paragraph with no blank line.</p>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h1_leading_space() {
    check(Case {
        source: " # This is an H1",
        expected: "<p># This is an H1</p>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h1_open() {
    check(Case {
        source: "# This is an H1",
        expected: "<h1>This is an H1</h1>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h1_open_missing_space() {
    check(Case {
        source: "#This is an H1",
        expected: "<h1>This is an H1</h1>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h1_open_trailing_space() {
    check(Case {
        source: "# This is an H1 ",
        expected: "<h1>This is an H1</h1>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h2_closed() {
    check(Case {
        source: "## This is an H2 ##",
        expected: "<h2>This is an H2</h2>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h2_closed_mismatch() {
    check(Case {
        source: "## This is an H2 #",
        expected: "<h2>This is an H2</h2>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h2_closed_missing_space() {
    check(Case {
        source: "##This is an H2##",
        expected: "<h2>This is an H2</h2>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h2_closed_trailing_space() {
    check(Case {
        source: "## This is an H2 ## ",
        expected: "<h2>This is an H2 ##</h2>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h2_followed_by_p() {
    check(Case {
        source: "## This is an H2\nFollowed by a Paragraph with no blank line.",
        expected: "<h2>This is an H2</h2>\n<p>Followed by a Paragraph with no blank line.</p>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h2_leading_space() {
    check(Case {
        source: " ## This is an H2",
        expected: "<p>## This is an H2</p>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h2_open() {
    check(Case {
        source: "## This is an H2",
        expected: "<h2>This is an H2</h2>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h2_open_missing_space() {
    check(Case {
        source: "##This is an H2",
        expected: "<h2>This is an H2</h2>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h2_open_trailing_space() {
    check(Case {
        source: "## This is an H2 ",
        expected: "<h2>This is an H2</h2>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h3_closed() {
    check(Case {
        source: "### This is an H3 ###",
        expected: "<h3>This is an H3</h3>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h3_closed_mismatch() {
    check(Case {
        source: "### This is an H3 #",
        expected: "<h3>This is an H3</h3>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h3_closed_missing_space() {
    check(Case {
        source: "###This is an H3###",
        expected: "<h3>This is an H3</h3>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h3_closed_trailing_space() {
    check(Case {
        source: "### This is an H3 ### ",
        expected: "<h3>This is an H3 ###</h3>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h3_followed_by_p() {
    check(Case {
        source: "### This is an H3\nFollowed by a Paragraph with no blank line.",
        expected: "<h3>This is an H3</h3>\n<p>Followed by a Paragraph with no blank line.</p>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h3_leading_space() {
    check(Case {
        source: " ### This is an H3",
        expected: "<p>### This is an H3</p>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h3_open() {
    check(Case {
        source: "### This is an H3",
        expected: "<h3>This is an H3</h3>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h3_open_missing_space() {
    check(Case {
        source: "###This is an H3",
        expected: "<h3>This is an H3</h3>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h3_open_trailing_space() {
    check(Case {
        source: "### This is an H3 ",
        expected: "<h3>This is an H3</h3>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h4_closed() {
    check(Case {
        source: "#### This is an H4 ####",
        expected: "<h4>This is an H4</h4>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h4_closed_mismatch() {
    check(Case {
        source: "#### This is an H4 #",
        expected: "<h4>This is an H4</h4>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h4_closed_missing_space() {
    check(Case {
        source: "####This is an H4####",
        expected: "<h4>This is an H4</h4>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h4_closed_trailing_space() {
    check(Case {
        source: "#### This is an H4 #### ",
        expected: "<h4>This is an H4 ####</h4>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h4_followed_by_p() {
    check(Case {
        source: "#### This is an H4\nFollowed by a Paragraph with no blank line.",
        expected: "<h4>This is an H4</h4>\n<p>Followed by a Paragraph with no blank line.</p>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h4_leading_space() {
    check(Case {
        source: " #### This is an H4",
        expected: "<p>#### This is an H4</p>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h4_open() {
    check(Case {
        source: "#### This is an H4",
        expected: "<h4>This is an H4</h4>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h4_open_missing_space() {
    check(Case {
        source: "####This is an H4",
        expected: "<h4>This is an H4</h4>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h4_open_trailing_space() {
    check(Case {
        source: "#### This is an H4 ",
        expected: "<h4>This is an H4</h4>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h5_closed() {
    check(Case {
        source: "##### This is an H5 #####",
        expected: "<h5>This is an H5</h5>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h5_closed_mismatch() {
    check(Case {
        source: "##### This is an H5 #",
        expected: "<h5>This is an H5</h5>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h5_closed_missing_space() {
    check(Case {
        source: "#####This is an H5#####",
        expected: "<h5>This is an H5</h5>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h5_closed_trailing_space() {
    check(Case {
        source: "##### This is an H5 ##### ",
        expected: "<h5>This is an H5 #####</h5>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h5_followed_by_p() {
    check(Case {
        source: "##### This is an H5\nFollowed by a Paragraph with no blank line.",
        expected: "<h5>This is an H5</h5>\n<p>Followed by a Paragraph with no blank line.</p>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h5_leading_space() {
    check(Case {
        source: " ##### This is an H5",
        expected: "<p>##### This is an H5</p>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h5_open() {
    check(Case {
        source: "##### This is an H5",
        expected: "<h5>This is an H5</h5>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h5_open_missing_space() {
    check(Case {
        source: "#####This is an H5",
        expected: "<h5>This is an H5</h5>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h5_open_trailing_space() {
    check(Case {
        source: "##### This is an H5 ",
        expected: "<h5>This is an H5</h5>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h6_closed() {
    check(Case {
        source: "###### This is an H6 ######",
        expected: "<h6>This is an H6</h6>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h6_closed_mismatch() {
    check(Case {
        source: "###### This is an H6 #",
        expected: "<h6>This is an H6</h6>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h6_closed_missing_space() {
    check(Case {
        source: "######This is an H6######",
        expected: "<h6>This is an H6</h6>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h6_closed_trailing_space() {
    check(Case {
        source: "###### This is an H6 ###### ",
        expected: "<h6>This is an H6 ######</h6>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h6_followed_by_p() {
    check(Case {
        source: "###### This is an H6\nFollowed by a Paragraph with no blank line.",
        expected: "<h6>This is an H6</h6>\n<p>Followed by a Paragraph with no blank line.</p>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h6_leading_space() {
    check(Case {
        source: " ###### This is an H6",
        expected: "<p>###### This is an H6</p>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h6_open() {
    check(Case {
        source: "###### This is an H6",
        expected: "<h6>This is an H6</h6>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h6_open_missing_space() {
    check(Case {
        source: "######This is an H6",
        expected: "<h6>This is an H6</h6>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_hash_h6_open_trailing_space() {
    check(Case {
        source: "###### This is an H6 ",
        expected: "<h6>This is an H6</h6>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_no_blank_lines_between_hashs() {
    check(Case {
        source: "# This is an H1\n## This is an H2",
        expected: "<h1>This is an H1</h1>\n<h2>This is an H2</h2>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_p_followed_by_hash() {
    check(Case {
        source: "This is a Paragraph.\n# Followed by an H1 with no blank line.",
        expected: "<p>This is a Paragraph.</p>\n<h1>Followed by an H1 with no blank line.</h1>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_random_hash_levels() {
    check(Case {
        source: "### H3\n###### H6\n# H1\n##### H5\n#### H4\n## H2\n### H3",
        expected: "<h3>H3</h3>\n<h6>H6</h6>\n<h1>H1</h1>\n<h5>H5</h5>\n<h4>H4</h4>\n<h2>H2</h2>\n<h3>H3</h3>",
        ..Case::new()
    });
}

#[test]
fn hash_headers_unescaped_hash() {
    check(Case {
        source: "### H3 \\\\###",
        expected: "<h3>H3 \\</h3>",
        ..Case::new()
    });
}

// TestSetextHeaders

#[test]
fn setext_headers_setext_h1() {
    check(Case {
        source: "This is an H1\n=============",
        expected: "<h1>This is an H1</h1>",
        ..Case::new()
    });
}

#[test]
fn setext_headers_setext_h1_followed_by_p() {
    check(Case {
        source: "This is an H1\n=============\nFollowed by a Paragraph with no blank line.",
        expected: "<h1>This is an H1</h1>\n<p>Followed by a Paragraph with no blank line.</p>",
        ..Case::new()
    });
}

#[test]
fn setext_headers_setext_h1_mismatched_length() {
    check(Case {
        source: "This is an H1\n===",
        expected: "<h1>This is an H1</h1>",
        ..Case::new()
    });
}

#[test]
fn setext_headers_setext_h2() {
    check(Case {
        source: "This is an H2\n-------------",
        expected: "<h2>This is an H2</h2>",
        ..Case::new()
    });
}

#[test]
fn setext_headers_setext_h2_followed_by_p() {
    check(Case {
        source: "This is an H2\n-------------\nFollowed by a Paragraph with no blank line.",
        expected: "<h2>This is an H2</h2>\n<p>Followed by a Paragraph with no blank line.</p>",
        ..Case::new()
    });
}

#[test]
fn setext_headers_setext_h2_mismatched_length() {
    check(Case {
        source: "This is an H2\n---",
        expected: "<h2>This is an H2</h2>",
        ..Case::new()
    });
}

#[test]
fn setext_headers_setext_mixed_chars_not_h1() {
    check(Case {
        source: "This is not an H1\n=-",
        expected: "<p>This is not an H1\n=-</p>",
        ..Case::new()
    });
}

#[test]
fn setext_headers_setext_mixed_chars_not_h2() {
    check(Case {
        source: "This is not an H2\n-=",
        expected: "<p>This is not an H2\n-=</p>",
        ..Case::new()
    });
}

#[test]
fn setext_headers_setext_mixed_multiple_chars() {
    check(Case {
        source: "Not a Header\n=-=-",
        expected: "<p>Not a Header\n=-=-</p>",
        ..Case::new()
    });
}
