//! Ported from `tests/test_syntax/blocks/test_code_blocks.py`.

use super::super::support::{check, Case};

// TestCodeBlocks

#[test]
fn codeblock_escape() {
    check(Case {
        source: "    <foo & bar>",
        expected: "<pre><code>&lt;foo &amp; bar&gt;\n</code></pre>",
        ..Case::new()
    });
}

#[test]
fn codeblock_second_line() {
    check(Case {
        source: "\n    Code on the second line",
        expected: "<pre><code>Code on the second line\n</code></pre>",
        ..Case::new()
    });
}

#[test]
fn codeblock_with_blankline() {
    check(Case {
        source: "    # Line 1\n\n    # Line 2\n",
        expected: "<pre><code># Line 1\n\n# Line 2\n</code></pre>",
        ..Case::new()
    });
}

#[test]
fn multiline_codeblock() {
    check(Case {
        source: "    # Line 1\n    # Line 2\n",
        expected: "<pre><code># Line 1\n# Line 2\n</code></pre>",
        ..Case::new()
    });
}

#[test]
fn spaced_codeblock() {
    check(Case {
        source: "    # A code block.",
        expected: "<pre><code># A code block.\n</code></pre>",
        ..Case::new()
    });
}

#[test]
fn tabbed_codeblock() {
    check(Case {
        source: "\t# A code block.",
        expected: "<pre><code># A code block.\n</code></pre>",
        ..Case::new()
    });
}
