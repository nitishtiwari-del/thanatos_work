//! Ported from `tests/test_syntax/extensions/test_fenced_code.py`.

use super::super::support::{check, Case};

// TestFencedCode

#[test]
fn basic_fence() {
    check(Case {
        source: "A paragraph before a fenced code block:\n\n```\nFenced code block\n```",
        expected: "<p>A paragraph before a fenced code block:</p>\n<pre><code>Fenced code block\n</code></pre>",
        extensions: &["fenced_code"],
        ..Case::new()
    });
}

#[test]
fn fenced_code_attr_name_sanitized_no_codehilite_with_attr_list() {
    check(Case {
        source: "``` { .python x><svg/onload=alert(1) }\n# Some python code\n```",
        expected: "<pre><code class=\"language-python\" x_svg_onload=\"alert(1)\"># Some python code\n</code></pre>",
        extensions: &["fenced_code", "attr_list"],
        ..Case::new()
    });
}

#[test]
fn fenced_code_curly_in_attrs() {
    check(Case {
        source: "``` { data-test=\"{}\" }\n# Some python code\n```",
        expected: "<pre><code data-test=\"{}\"># Some python code\n</code></pre>",
        extensions: &["fenced_code", "attr_list"],
        ..Case::new()
    });
}

#[test]
fn fenced_code_escaped_attrs() {
    check(Case {
        source: "``` { .\"weird #\"foo bar=\">baz }\n# Some python code\n```",
        expected: "<pre id=\"&quot;foo\"><code class=\"language-&quot;weird\" bar=\"&quot;&gt;baz\"># Some python code\n</code></pre>",
        extensions: &["fenced_code", "attr_list"],
        ..Case::new()
    });
}

#[test]
fn fenced_code_mismatched_curly_in_attrs() {
    check(Case {
        source: "``` { data-test=\"{}\" } }\n# Some python code\n```\n```\ntest\n```",
        expected: "<p>``` { data-test=\"{}\" } }</p>\n<h1>Some python code</h1>\n<pre><code></code></pre>\n<p>test\n```</p>",
        extensions: &["fenced_code", "attr_list"],
        ..Case::new()
    });
}

#[test]
fn fenced_id_and_lang_and_class_in_attr() {
    check(Case {
        source: "``` { .python #foo .bar }\n# Some python code\n```",
        expected: "<pre id=\"foo\" class=\"bar\"><code class=\"language-python\"># Some python code\n</code></pre>",
        extensions: &["fenced_code"],
        ..Case::new()
    });
}

#[test]
fn fenced_id_and_lang_in_attr() {
    check(Case {
        source: "``` { .python #foo }\n# Some python code\n```",
        expected:
            "<pre id=\"foo\"><code class=\"language-python\"># Some python code\n</code></pre>",
        extensions: &["fenced_code"],
        ..Case::new()
    });
}

#[test]
fn fenced_id_in_attr() {
    check(Case {
        source: "``` { #foo }\n# Some python code\n```",
        expected: "<pre id=\"foo\"><code># Some python code\n</code></pre>",
        extensions: &["fenced_code"],
        ..Case::new()
    });
}

#[test]
fn fenced_language_id_and_pygments_disabled_in_attr_no_codehilite() {
    check(Case {
        source: "``` { .python #foo use_pygments=False }\n# Some python code\n```",
        expected:
            "<pre id=\"foo\"><code class=\"language-python\"># Some python code\n</code></pre>",
        extensions: &["fenced_code"],
        ..Case::new()
    });
}

#[test]
fn fenced_language_id_and_pygments_enabled_in_attr_no_codehilite() {
    check(Case {
        source: "``` { .python #foo use_pygments=True }\n# Some python code\n```",
        expected:
            "<pre id=\"foo\"><code class=\"language-python\"># Some python code\n</code></pre>",
        extensions: &["fenced_code"],
        ..Case::new()
    });
}

#[test]
fn fenced_language_in_attr() {
    check(Case {
        source: "``` {.python}\n# Some python code\n```",
        expected: "<pre><code class=\"language-python\"># Some python code\n</code></pre>",
        extensions: &["fenced_code"],
        ..Case::new()
    });
}

#[test]
fn fenced_language_no_codehilite_with_attr_list() {
    check(Case {
        source: "``` { .python foo=bar }\n# Some python code\n```",
        expected:
            "<pre><code class=\"language-python\" foo=\"bar\"># Some python code\n</code></pre>",
        extensions: &["fenced_code", "attr_list"],
        ..Case::new()
    });
}

#[test]
fn fenced_language_no_dot() {
    check(Case {
        source: "``` python\n# Some python code\n```",
        expected: "<pre><code class=\"language-python\"># Some python code\n</code></pre>",
        extensions: &["fenced_code"],
        ..Case::new()
    });
}

#[test]
fn fenced_language_pygments_disabled_in_attr_no_codehilite_with_attr_list() {
    check(Case {
        source: "``` { .python foo=bar use_pygments=False }\n# Some python code\n```",
        expected:
            "<pre><code class=\"language-python\" foo=\"bar\"># Some python code\n</code></pre>",
        extensions: &["fenced_code", "attr_list"],
        ..Case::new()
    });
}

#[test]
fn fenced_language_pygments_enabled_in_attr_no_codehilite_with_attr_list() {
    check(Case {
        source: "``` { .python foo=bar use_pygments=True }\n# Some python code\n```",
        expected: "<pre><code class=\"language-python\"># Some python code\n</code></pre>",
        extensions: &["fenced_code", "attr_list"],
        ..Case::new()
    });
}

#[test]
fn fenced_language_with_dot() {
    check(Case {
        source: "``` .python\n# Some python code\n```",
        expected: "<pre><code class=\"language-python\"># Some python code\n</code></pre>",
        extensions: &["fenced_code"],
        ..Case::new()
    });
}

#[test]
fn fenced_multiple_classes_in_attr() {
    check(Case {
        source: "``` {.python .foo .bar}\n# Some python code\n```",
        expected: "<pre class=\"foo bar\"><code class=\"language-python\"># Some python code\n</code></pre>",
        extensions: &["fenced_code"],
        ..Case::new()
    });
}

#[test]
fn fenced_tildes() {
    check(Case {
        source: "~~~\n# Arbitrary code\n``` # these backticks will not close the block\n~~~",
        expected: "<pre><code># Arbitrary code\n``` # these backticks will not close the block\n</code></pre>",
        extensions: &["fenced_code"],
        ..Case::new()
    });
}

#[test]
fn nested_fence() {
    check(Case {
        source: "````\n\n```\n````",
        expected: "<pre><code>\n```\n</code></pre>",
        extensions: &["fenced_code"],
        ..Case::new()
    });
}

#[test]
fn fenced_code_in_raw_html() {
    check(Case {
        source: "<details>\n```\nBegone placeholders!\n```\n</details>",
        expected: "<details>\n\n<pre><code>Begone placeholders!\n</code></pre>\n\n</details>",
        extensions: &["fenced_code"],
        ..Case::new()
    });
}
