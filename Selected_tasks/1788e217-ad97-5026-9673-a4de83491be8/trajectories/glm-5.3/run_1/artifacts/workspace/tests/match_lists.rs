// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! The `match(fixtures, pattern, options)` assertions of the JavaScript
//! test suite: the outputs of a matcher called with `returnObject` over
//! a list of inputs, collected in first-seen order (a `Set`), optionally
//! compared after sorting as the tests' `equal` helper does.

mod support;

use support::{check_match_outputs, Pat, V};

#[test]
fn match_outputs_tables() {
    check_match_outputs(
        &["a", "b", "c"],
        &Pat::S("{a,b,c,d}"),
        &[],
        &["a", "b", "c"],
        false,
    );
    check_match_outputs(
        &["a", "b", "c"],
        &Pat::S("{a,b,c,d}"),
        &[("nobrace", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["1", "2", "3"],
        &Pat::S("{1..2}"),
        &[("nobrace", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(&[".dotfile"], &Pat::S("*"), &[], &[], false);
    check_match_outputs(&[".dotfile"], &Pat::S("**"), &[], &[], false);
    check_match_outputs(&["a/b/c/.dotfile.md"], &Pat::S("*.md"), &[], &[], false);
    check_match_outputs(
        &["a/b", "a/.b", ".a/b", ".a/.b"],
        &Pat::S("**"),
        &[],
        &["a/b"],
        false,
    );
    check_match_outputs(&["a/b/c/.dotfile"], &Pat::S("*.*"), &[], &[], false);
    check_match_outputs(
        &["a/b/c/.dotfile.md"],
        &Pat::S("**/.*"),
        &[],
        &["a/b/c/.dotfile.md"],
        false,
    );
    check_match_outputs(
        &["a/b/c/.dotfile.md"],
        &Pat::S("**/.*.md"),
        &[],
        &["a/b/c/.dotfile.md"],
        false,
    );
    check_match_outputs(
        &[".a", ".b", "c", "c.md"],
        &Pat::S("!.*"),
        &[],
        &["c", "c.md"],
        false,
    );
    check_match_outputs(
        &[".a", ".b", "c", "c.md"],
        &Pat::S("!.b"),
        &[],
        &[".a", "c", "c.md"],
        false,
    );
    check_match_outputs(
        &[".dotfile"],
        &Pat::S("*"),
        &[("dot", V::B(true))],
        &[".dotfile"],
        false,
    );
    check_match_outputs(
        &[".dotfile"],
        &Pat::S("**"),
        &[("dot", V::B(true))],
        &[".dotfile"],
        false,
    );
    check_match_outputs(
        &["a/b", "a/.b", ".a/b", ".a/.b"],
        &Pat::S("**"),
        &[("dot", V::B(true))],
        &["a/b", "a/.b", ".a/b", ".a/.b"],
        false,
    );
    check_match_outputs(
        &["a/b", "a/.b", "a/.b", ".a/.b"],
        &Pat::S("a/{.*,**}"),
        &[("dot", V::B(true))],
        &["a/b", "a/.b"],
        false,
    );
    check_match_outputs(
        &["a/b", "a/.b", "a/.b", ".a/.b"],
        &Pat::S("{.*,**}"),
        &[],
        &["a/b"],
        false,
    );
    check_match_outputs(
        &["a/b", "a/.b", "a/.b", ".a/.b"],
        &Pat::S("{.*,**}"),
        &[("dot", V::B(true))],
        &["a/b", "a/.b", ".a/.b"],
        false,
    );
    check_match_outputs(
        &[".dotfile"],
        &Pat::S(".dotfile"),
        &[("dot", V::B(true))],
        &[".dotfile"],
        false,
    );
    check_match_outputs(
        &[".dotfile.md"],
        &Pat::S(".*.md"),
        &[("dot", V::B(true))],
        &[".dotfile.md"],
        false,
    );
    check_match_outputs(
        &[".dotfile"],
        &Pat::S("*.*"),
        &[("dot", V::B(true))],
        &[".dotfile"],
        false,
    );
    check_match_outputs(
        &[".a", ".b", "c", "c.md"],
        &Pat::S("*.*"),
        &[("dot", V::B(true))],
        &[".a", ".b", "c.md"],
        false,
    );
    check_match_outputs(
        &[".dotfile"],
        &Pat::S("*.md"),
        &[("dot", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &[".verb.txt"],
        &Pat::S("*.md"),
        &[("dot", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["a/b/c/.dotfile"],
        &Pat::S("*.md"),
        &[("dot", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["a/b/c/.dotfile.md"],
        &Pat::S("*.md"),
        &[("dot", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["a/b/c/.verb.md"],
        &Pat::S("**/*.md"),
        &[("dot", V::B(true))],
        &["a/b/c/.verb.md"],
        false,
    );
    check_match_outputs(
        &["foo.md"],
        &Pat::S("*.md"),
        &[("dot", V::B(true))],
        &["foo.md"],
        false,
    );
    check_match_outputs(
        &[".a", ".b", "c", "c.md"],
        &Pat::S("!.*"),
        &[],
        &["c", "c.md"],
        false,
    );
    check_match_outputs(
        &[".a", ".b", "c", "c.md"],
        &Pat::S("!(.*)"),
        &[],
        &["c", "c.md"],
        false,
    );
    check_match_outputs(
        &[".a", ".b", "c", "c.md"],
        &Pat::S("!(.*)*"),
        &[],
        &["c", "c.md"],
        false,
    );
    check_match_outputs(
        &[".a", ".b", "c", "c.md"],
        &Pat::S("!*.*"),
        &[],
        &[".a", ".b", "c"],
        false,
    );
    check_match_outputs(
        &[".dotfile"],
        &Pat::S("*.*"),
        &[("dot", V::B(true))],
        &[".dotfile"],
        false,
    );
    check_match_outputs(
        &[".dotfile"],
        &Pat::S("*.md"),
        &[("dot", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &[".dotfile"],
        &Pat::S(".dotfile"),
        &[("dot", V::B(true))],
        &[".dotfile"],
        false,
    );
    check_match_outputs(
        &[".dotfile.md"],
        &Pat::S(".*.md"),
        &[("dot", V::B(true))],
        &[".dotfile.md"],
        false,
    );
    check_match_outputs(
        &[".verb.txt"],
        &Pat::S("*.md"),
        &[("dot", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &[".verb.txt"],
        &Pat::S("*.md"),
        &[("dot", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["a/b/c/.dotfile"],
        &Pat::S("*.md"),
        &[("dot", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["a/b/c/.dotfile.md"],
        &Pat::S("**/*.md"),
        &[("dot", V::B(true))],
        &["a/b/c/.dotfile.md"],
        false,
    );
    check_match_outputs(
        &["a/b/c/.dotfile.md"],
        &Pat::S("**/.*"),
        &[("dot", V::B(false))],
        &["a/b/c/.dotfile.md"],
        false,
    );
    check_match_outputs(
        &["a/b/c/.dotfile.md"],
        &Pat::S("**/.*.md"),
        &[("dot", V::B(false))],
        &["a/b/c/.dotfile.md"],
        false,
    );
    check_match_outputs(
        &["a/b/c/.dotfile.md"],
        &Pat::S("*.md"),
        &[("dot", V::B(false))],
        &[],
        false,
    );
    check_match_outputs(
        &["a/b/c/.dotfile.md"],
        &Pat::S("*.md"),
        &[("dot", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["a/b/c/.verb.md"],
        &Pat::S("**/*.md"),
        &[("dot", V::B(true))],
        &["a/b/c/.verb.md"],
        false,
    );
    check_match_outputs(
        &["d.md"],
        &Pat::S("*.md"),
        &[("dot", V::B(true))],
        &["d.md"],
        false,
    );
    check_match_outputs(
        &["a/./b", "a/../b", "a/c/b", "a/.d/b"],
        &Pat::S("a/*/b"),
        &[("dot", V::B(true))],
        &["a/c/b", "a/.d/b"],
        false,
    );
    check_match_outputs(
        &["a/./b", "a/../b", "a/c/b", "a/.d/b"],
        &Pat::S("a/.*/b"),
        &[],
        &["a/.d/b"],
        false,
    );
    check_match_outputs(
        &["a/./b", "a/../b", "a/c/b", "a/.d/b"],
        &Pat::S("a/.*/b"),
        &[("dot", V::B(true))],
        &["a/.d/b"],
        false,
    );
    check_match_outputs(&["a\\b", "a/b", "ab"], &Pat::S("a/b"), &[], &["a/b"], false);
    check_match_outputs(&["a/b", "ab"], &Pat::S("a/b"), &[], &["a/b"], false);
    check_match_outputs(
        &[
            "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
            "abq", "axy zc", "axy", "axy.zc", "axyzc",
        ],
        &Pat::S("ab?bc"),
        &[],
        &["abbbc"],
        false,
    );
    check_match_outputs(
        &[
            "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
            "abq", "axy zc", "axy", "axy.zc", "axyzc",
        ],
        &Pat::S("ab*c"),
        &[],
        &["abbbbc", "abbbc", "abbc", "abc"],
        false,
    );
    check_match_outputs(
        &[
            "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
            "abq", "axy zc", "axy", "axy.zc", "axyzc",
        ],
        &Pat::S("a+(b)bc"),
        &[],
        &["abbbbc", "abbbc", "abbc"],
        false,
    );
    check_match_outputs(
        &[
            "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
            "abq", "axy zc", "axy", "axy.zc", "axyzc",
        ],
        &Pat::S("^abc$"),
        &[],
        &[],
        false,
    );
    check_match_outputs(
        &[
            "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
            "abq", "axy zc", "axy", "axy.zc", "axyzc",
        ],
        &Pat::S("a.c"),
        &[],
        &["a.c"],
        false,
    );
    check_match_outputs(
        &[
            "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
            "abq", "axy zc", "axy", "axy.zc", "axyzc",
        ],
        &Pat::S("a.*c"),
        &[],
        &["a.c", "a.xy.zc", "a.zc"],
        false,
    );
    check_match_outputs(
        &[
            "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
            "abq", "axy zc", "axy", "axy.zc", "axyzc",
        ],
        &Pat::S("a*c"),
        &[],
        &[
            "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
            "axy zc", "axy.zc", "axyzc",
        ],
        false,
    );
    check_match_outputs(
        &[
            "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
            "abq", "axy zc", "axy", "axy.zc", "axyzc",
        ],
        &Pat::S("a[\\w]+c"),
        &[],
        &["a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc", "axyzc"],
        false,
    );
    check_match_outputs(
        &[
            "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
            "abq", "axy zc", "axy", "axy.zc", "axyzc",
        ],
        &Pat::S("a[\\W]+c"),
        &[],
        &["a c", "a.c"],
        false,
    );
    check_match_outputs(
        &[
            "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
            "abq", "axy zc", "axy", "axy.zc", "axyzc",
        ],
        &Pat::S("a[\\d]+c"),
        &[],
        &["a123c", "a1c"],
        false,
    );
    check_match_outputs(
        &["foo@#$%123ASD #$$%^&", "foo!@#$asdfl;", "123"],
        &Pat::S("[\\d]+"),
        &[],
        &["123"],
        false,
    );
    check_match_outputs(
        &["a123c", "abbbc"],
        &Pat::S("a[\\D]+c"),
        &[],
        &["abbbc"],
        false,
    );
    check_match_outputs(
        &["foo", " foo "],
        &Pat::S("(f|o)+\\b"),
        &[],
        &["foo"],
        false,
    );
    check_match_outputs(
        &[
            "a",
            "a/",
            "a/a",
            "a/a/",
            "a/a/a",
            "a/a/a/",
            "a/a/a/a",
            "a/a/a/a/",
            "a/a/a/a/a",
            "a/a/a/a/a/",
            "a/a/b",
            "a/a/b/",
            "a/b",
            "a/b/",
            "a/b/c/.d/e/",
            "a/c",
            "a/c/",
            "a/b",
            "a/x/",
            "b",
            "b/",
            "x/y",
            "x/y/",
            "z/z",
            "z/z/",
        ],
        &Pat::S("**a/a/*/"),
        &[],
        &["a/a/a/", "a/a/b/"],
        false,
    );
    check_match_outputs(
        &[".md", "a.md", "a/b/c.md", ".txt"],
        &Pat::S("**/*.md"),
        &[],
        &["a.md", "a/b/c.md"],
        false,
    );
    check_match_outputs(
        &[".md/.md", ".md", "a/.md", "a/b/.md"],
        &Pat::S("**/.md"),
        &[],
        &[".md", "a/.md", "a/b/.md"],
        false,
    );
    check_match_outputs(
        &[".md/.md", ".md/foo/.md", ".md", "a/.md", "a/b/.md"],
        &Pat::S(".md/**/.md"),
        &[],
        &[".md/.md", ".md/foo/.md"],
        false,
    );
    check_match_outputs(
        &[
            "a",
            "a/",
            "a/a",
            "a/a/",
            "a/a/a",
            "a/a/a/",
            "a/a/a/a",
            "a/a/a/a/",
            "a/a/a/a/a",
            "a/a/a/a/a/",
            "a/a/b",
            "a/a/b/",
            "a/b",
            "a/b/",
            "a/b/c/.d/e/",
            "a/c",
            "a/c/",
            "a/b",
            "a/x/",
            "b",
            "b/",
            "x/y",
            "x/y/",
            "z/z",
            "z/z/",
        ],
        &Pat::S("**/*/a/"),
        &[],
        &["a/a/", "a/a/a/", "a/a/a/a/", "a/a/a/a/a/"],
        false,
    );
    check_match_outputs(
        &[
            "a",
            "a/",
            "a/a",
            "a/a/",
            "a/a/a",
            "a/a/a/",
            "a/a/a/a",
            "a/a/a/a/",
            "a/a/a/a/a",
            "a/a/a/a/a/",
            "a/a/b",
            "a/a/b/",
            "a/b",
            "a/b/",
            "a/b/c/.d/e/",
            "a/c",
            "a/c/",
            "a/b",
            "a/x/",
            "b",
            "b/",
            "x/y",
            "x/y/",
            "z/z",
            "z/z/",
        ],
        &Pat::S("**/*/a/*/"),
        &[],
        &["a/a/a/", "a/a/a/a/", "a/a/a/a/a/", "a/a/b/"],
        false,
    );
    check_match_outputs(
        &[
            "a",
            "a/",
            "a/a",
            "a/a/",
            "a/a/a",
            "a/a/a/",
            "a/a/a/a",
            "a/a/a/a/",
            "a/a/a/a/a",
            "a/a/a/a/a/",
            "a/a/b",
            "a/a/b/",
            "a/b",
            "a/b/",
            "a/b/c/.d/e/",
            "a/c",
            "a/c/",
            "a/b",
            "a/x/",
            "b",
            "b/",
            "x/y",
            "x/y/",
            "z/z",
            "z/z/",
        ],
        &Pat::S("**/*/x/"),
        &[],
        &["a/x/"],
        false,
    );
    check_match_outputs(
        &[
            "a",
            "a/",
            "a/a",
            "a/a/",
            "a/a/a",
            "a/a/a/",
            "a/a/a/a",
            "a/a/a/a/",
            "a/a/a/a/a",
            "a/a/a/a/a/",
            "a/a/b",
            "a/a/b/",
            "a/b",
            "a/b/",
            "a/b/c/.d/e/",
            "a/c",
            "a/c/",
            "a/b",
            "a/x/",
            "b",
            "b/",
            "x/y",
            "x/y/",
            "z/z",
            "z/z/",
        ],
        &Pat::S("**/*/*/*/*/"),
        &[],
        &["a/a/a/a/", "a/a/a/a/a/"],
        false,
    );
    check_match_outputs(
        &[
            "a",
            "a/",
            "a/a",
            "a/a/",
            "a/a/a",
            "a/a/a/",
            "a/a/a/a",
            "a/a/a/a/",
            "a/a/a/a/a",
            "a/a/a/a/a/",
            "a/a/b",
            "a/a/b/",
            "a/b",
            "a/b/",
            "a/b/c/.d/e/",
            "a/c",
            "a/c/",
            "a/b",
            "a/x/",
            "b",
            "b/",
            "x/y",
            "x/y/",
            "z/z",
            "z/z/",
        ],
        &Pat::S("**/*/*/*/*/*/"),
        &[],
        &["a/a/a/a/a/"],
        false,
    );
    check_match_outputs(
        &[
            "a",
            "a/",
            "a/a",
            "a/a/",
            "a/a/a",
            "a/a/a/",
            "a/a/a/a",
            "a/a/a/a/",
            "a/a/a/a/a",
            "a/a/a/a/a/",
            "a/a/b",
            "a/a/b/",
            "a/b",
            "a/b/",
            "a/b/c/.d/e/",
            "a/c",
            "a/c/",
            "a/b",
            "a/x/",
            "b",
            "b/",
            "x/y",
            "x/y/",
            "z/z",
            "z/z/",
        ],
        &Pat::S("*a/a/*/"),
        &[],
        &["a/a/a/", "a/a/b/"],
        false,
    );
    check_match_outputs(
        &[
            "a",
            "a/",
            "a/a",
            "a/a/",
            "a/a/a",
            "a/a/a/",
            "a/a/a/a",
            "a/a/a/a/",
            "a/a/a/a/a",
            "a/a/a/a/a/",
            "a/a/b",
            "a/a/b/",
            "a/b",
            "a/b/",
            "a/b/c/.d/e/",
            "a/c",
            "a/c/",
            "a/b",
            "a/x/",
            "b",
            "b/",
            "x/y",
            "x/y/",
            "z/z",
            "z/z/",
        ],
        &Pat::S("**a/a/*/"),
        &[],
        &["a/a/a/", "a/a/b/"],
        false,
    );
    check_match_outputs(
        &[
            "a",
            "a/",
            "a/a",
            "a/a/",
            "a/a/a",
            "a/a/a/",
            "a/a/a/a",
            "a/a/a/a/",
            "a/a/a/a/a",
            "a/a/a/a/a/",
            "a/a/b",
            "a/a/b/",
            "a/b",
            "a/b/",
            "a/b/c/.d/e/",
            "a/c",
            "a/c/",
            "a/b",
            "a/x/",
            "b",
            "b/",
            "x/y",
            "x/y/",
            "z/z",
            "z/z/",
        ],
        &Pat::S("**/a/*/*/"),
        &[],
        &["a/a/a/", "a/a/a/a/", "a/a/a/a/a/", "a/a/b/"],
        false,
    );
    check_match_outputs(
        &[
            "a",
            "a/",
            "a/a",
            "a/a/",
            "a/a/a",
            "a/a/a/",
            "a/a/a/a",
            "a/a/a/a/",
            "a/a/a/a/a",
            "a/a/a/a/a/",
            "a/a/b",
            "a/a/b/",
            "a/b",
            "a/b/",
            "a/b/c/.d/e/",
            "a/c",
            "a/c/",
            "a/b",
            "a/x/",
            "b",
            "b/",
            "x/y",
            "x/y/",
            "z/z",
            "z/z/",
        ],
        &Pat::S("**/a/*/*/*/"),
        &[],
        &["a/a/a/a/", "a/a/a/a/a/"],
        false,
    );
    check_match_outputs(
        &[
            "a",
            "a/",
            "a/a",
            "a/a/",
            "a/a/a",
            "a/a/a/",
            "a/a/a/a",
            "a/a/a/a/",
            "a/a/a/a/a",
            "a/a/a/a/a/",
            "a/a/b",
            "a/a/b/",
            "a/b",
            "a/b/",
            "a/b/c/.d/e/",
            "a/c",
            "a/c/",
            "a/b",
            "a/x/",
            "b",
            "b/",
            "x/y",
            "x/y/",
            "z/z",
            "z/z/",
        ],
        &Pat::S("**/a/*/*/*/*/"),
        &[],
        &["a/a/a/a/a/"],
        false,
    );
    check_match_outputs(
        &[
            "a",
            "a/",
            "a/a",
            "a/a/",
            "a/a/a",
            "a/a/a/",
            "a/a/a/a",
            "a/a/a/a/",
            "a/a/a/a/a",
            "a/a/a/a/a/",
            "a/a/b",
            "a/a/b/",
            "a/b",
            "a/b/",
            "a/b/c/.d/e/",
            "a/c",
            "a/c/",
            "a/b",
            "a/x/",
            "b",
            "b/",
            "x/y",
            "x/y/",
            "z/z",
            "z/z/",
        ],
        &Pat::S("**/a/*/a/"),
        &[],
        &["a/a/a/", "a/a/a/a/", "a/a/a/a/a/"],
        false,
    );
    check_match_outputs(
        &[
            "a",
            "a/",
            "a/a",
            "a/a/",
            "a/a/a",
            "a/a/a/",
            "a/a/a/a",
            "a/a/a/a/",
            "a/a/a/a/a",
            "a/a/a/a/a/",
            "a/a/b",
            "a/a/b/",
            "a/b",
            "a/b/",
            "a/b/c/.d/e/",
            "a/c",
            "a/c/",
            "a/b",
            "a/x/",
            "b",
            "b/",
            "x/y",
            "x/y/",
            "z/z",
            "z/z/",
        ],
        &Pat::S("**/a/*/b/"),
        &[],
        &["a/a/b/"],
        false,
    );
    check_match_outputs(
        &[".md", "**a.md", "**.md", ".md", "**"],
        &Pat::S("\\*\\**.md"),
        &[],
        &["**a.md", "**.md"],
        false,
    );
    check_match_outputs(
        &[".md", "**a.md", "**.md", ".md", "**"],
        &Pat::S("\\*\\*.md"),
        &[],
        &["**.md"],
        false,
    );
    check_match_outputs(
        &[".md", "a.md", "a/b/c.md", ".txt"],
        &Pat::S("**/*.md"),
        &[],
        &["a.md", "a/b/c.md"],
        false,
    );
    check_match_outputs(
        &[".md/.md", ".md", "a/.md", "a/b/.md"],
        &Pat::S("**/.md"),
        &[],
        &[".md", "a/.md", "a/b/.md"],
        false,
    );
    check_match_outputs(
        &[".md/.md", ".md/foo/.md", ".md", "a/.md", "a/b/.md"],
        &Pat::S(".md/**/.md"),
        &[],
        &[".md/.md", ".md/foo/.md"],
        false,
    );
    check_match_outputs(
        &[
            ".gitignore",
            "a/b/z/.dotfile",
            "a/b/z/.dotfile.md",
            "a/b/z/.dotfile.md",
            "a/b/z/.dotfile.md",
        ],
        &Pat::S("a/**/z/.*.md"),
        &[],
        &["a/b/z/.dotfile.md"],
        false,
    );
    check_match_outputs(
        &[
            "a",
            "./a",
            "b",
            "a/a",
            "./a/b",
            "a/c",
            "./a/x",
            "./a/a/a",
            "a/a/b",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "x/y",
            "./z/z",
        ],
        &Pat::S("*"),
        &[("strictSlashes", V::B(true)), ("format", V::S("slashes"))],
        &["a", "b"],
        true,
    );
    check_match_outputs(
        &[
            "a",
            "./a",
            "b",
            "a/a",
            "./a/b",
            "a/c",
            "./a/x",
            "./a/a/a",
            "a/a/b",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "x/y",
            "./z/z",
        ],
        &Pat::S("**/a/**"),
        &[("strictSlashes", V::B(true)), ("format", V::S("slashes"))],
        &[
            "a/a",
            "a/c",
            "a/b",
            "a/x",
            "a/a/a",
            "a/a/b",
            "a/a/a/a",
            "a/a/a/a/a",
        ],
        true,
    );
    check_match_outputs(
        &[
            "a",
            "./a",
            "b",
            "a/a",
            "./a/b",
            "a/c",
            "./a/x",
            "./a/a/a",
            "a/a/b",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "x/y",
            "./z/z",
        ],
        &Pat::S("*/*"),
        &[("strictSlashes", V::B(true)), ("format", V::S("slashes"))],
        &["a/a", "a/b", "a/c", "a/x", "x/y", "z/z"],
        true,
    );
    check_match_outputs(
        &[
            "a",
            "./a",
            "b",
            "a/a",
            "./a/b",
            "a/c",
            "./a/x",
            "./a/a/a",
            "a/a/b",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "x/y",
            "./z/z",
        ],
        &Pat::S("*/*/*"),
        &[("strictSlashes", V::B(true)), ("format", V::S("slashes"))],
        &["a/a/a", "a/a/b"],
        true,
    );
    check_match_outputs(
        &[
            "a",
            "./a",
            "b",
            "a/a",
            "./a/b",
            "a/c",
            "./a/x",
            "./a/a/a",
            "a/a/b",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "x/y",
            "./z/z",
        ],
        &Pat::S("*/*/*/*"),
        &[("strictSlashes", V::B(true)), ("format", V::S("slashes"))],
        &["a/a/a/a"],
        true,
    );
    check_match_outputs(
        &[
            "a",
            "./a",
            "b",
            "a/a",
            "./a/b",
            "a/c",
            "./a/x",
            "./a/a/a",
            "a/a/b",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "x/y",
            "./z/z",
        ],
        &Pat::S("*/*/*/*/*"),
        &[("strictSlashes", V::B(true)), ("format", V::S("slashes"))],
        &["a/a/a/a/a"],
        true,
    );
    check_match_outputs(
        &[
            "a",
            "./a",
            "b",
            "a/a",
            "./a/b",
            "a/c",
            "./a/x",
            "./a/a/a",
            "a/a/b",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "x/y",
            "./z/z",
        ],
        &Pat::S("*"),
        &[("strictSlashes", V::B(true)), ("format", V::S("slashes"))],
        &["a", "b"],
        true,
    );
    check_match_outputs(
        &[
            "a",
            "./a",
            "b",
            "a/a",
            "./a/b",
            "a/c",
            "./a/x",
            "./a/a/a",
            "a/a/b",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "x/y",
            "./z/z",
        ],
        &Pat::S("**/a/**"),
        &[("strictSlashes", V::B(true)), ("format", V::S("slashes"))],
        &[
            "a/a",
            "a/c",
            "a/b",
            "a/x",
            "a/a/a",
            "a/a/b",
            "a/a/a/a",
            "a/a/a/a/a",
        ],
        true,
    );
    check_match_outputs(
        &[
            "a",
            "./a",
            "b",
            "a/a",
            "./a/b",
            "a/c",
            "./a/x",
            "./a/a/a",
            "a/a/b",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "x/y",
            "./z/z",
        ],
        &Pat::S("a/*/a"),
        &[("strictSlashes", V::B(true)), ("format", V::S("slashes"))],
        &["a/a/a"],
        true,
    );
    check_match_outputs(
        &[
            "a",
            "./a",
            "b",
            "a/a",
            "./a/b",
            "a/c",
            "./a/x",
            "./a/a/a",
            "a/a/b",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "x/y",
            "./z/z",
        ],
        &Pat::S("a/*"),
        &[("strictSlashes", V::B(true)), ("format", V::S("slashes"))],
        &["a/a", "a/b", "a/c", "a/x"],
        true,
    );
    check_match_outputs(
        &[
            "a",
            "./a",
            "b",
            "a/a",
            "./a/b",
            "a/c",
            "./a/x",
            "./a/a/a",
            "a/a/b",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "x/y",
            "./z/z",
        ],
        &Pat::S("a/*/*"),
        &[("strictSlashes", V::B(true)), ("format", V::S("slashes"))],
        &["a/a/a", "a/a/b"],
        true,
    );
    check_match_outputs(
        &[
            "a",
            "./a",
            "b",
            "a/a",
            "./a/b",
            "a/c",
            "./a/x",
            "./a/a/a",
            "a/a/b",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "x/y",
            "./z/z",
        ],
        &Pat::S("a/*/*/*"),
        &[("strictSlashes", V::B(true)), ("format", V::S("slashes"))],
        &["a/a/a/a"],
        true,
    );
    check_match_outputs(
        &[
            "a",
            "./a",
            "b",
            "a/a",
            "./a/b",
            "a/c",
            "./a/x",
            "./a/a/a",
            "a/a/b",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "x/y",
            "./z/z",
        ],
        &Pat::S("a/*/*/*/*"),
        &[("strictSlashes", V::B(true)), ("format", V::S("slashes"))],
        &["a/a/a/a/a"],
        true,
    );
    check_match_outputs(
        &[
            "a",
            "./a",
            "b",
            "a/a",
            "./a/b",
            "a/c",
            "./a/x",
            "./a/a/a",
            "a/a/b",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "x/y",
            "./z/z",
        ],
        &Pat::S("a/*/a"),
        &[("strictSlashes", V::B(true)), ("format", V::S("slashes"))],
        &["a/a/a"],
        true,
    );
    check_match_outputs(
        &[
            ".a",
            ".a/a",
            ".a/a/a",
            ".a/a/a/a",
            "a",
            "a/.a",
            "a/a",
            "a/a/.a",
            "a/a/a",
            "a/a/a/a",
            "a/a/a/a/a",
            "a/a/b",
            "a/b",
            "a/b/c",
            "a/c",
            "a/x",
            "b",
            "b/b/b",
            "b/b/c",
            "c/c/c",
            "e/f/g",
            "h/i/a",
            "x/x/x",
            "x/y",
            "z/z",
            "z/z/z",
        ],
        &Pat::S("*"),
        &[
            ("ignore", V::A(&[V::S("a/**")])),
            ("strictSlashes", V::B(true)),
        ],
        &["a", "b"],
        false,
    );
    check_match_outputs(
        &[
            ".a",
            ".a/a",
            ".a/a/a",
            ".a/a/a/a",
            "a",
            "a/.a",
            "a/a",
            "a/a/.a",
            "a/a/a",
            "a/a/a/a",
            "a/a/a/a/a",
            "a/a/b",
            "a/b",
            "a/b/c",
            "a/c",
            "a/x",
            "b",
            "b/b/b",
            "b/b/c",
            "c/c/c",
            "e/f/g",
            "h/i/a",
            "x/x/x",
            "x/y",
            "z/z",
            "z/z/z",
        ],
        &Pat::S("*"),
        &[
            ("ignore", V::A(&[V::S("a/**")])),
            ("strictSlashes", V::B(false)),
        ],
        &["b"],
        false,
    );
    check_match_outputs(
        &[
            ".a",
            ".a/a",
            ".a/a/a",
            ".a/a/a/a",
            "a",
            "a/.a",
            "a/a",
            "a/a/.a",
            "a/a/a",
            "a/a/a/a",
            "a/a/a/a/a",
            "a/a/b",
            "a/b",
            "a/b/c",
            "a/c",
            "a/x",
            "b",
            "b/b/b",
            "b/b/c",
            "c/c/c",
            "e/f/g",
            "h/i/a",
            "x/x/x",
            "x/y",
            "z/z",
            "z/z/z",
        ],
        &Pat::S("*"),
        &[("ignore", V::S("**/a"))],
        &["b"],
        false,
    );
    check_match_outputs(
        &[
            ".a",
            ".a/a",
            ".a/a/a",
            ".a/a/a/a",
            "a",
            "a/.a",
            "a/a",
            "a/a/.a",
            "a/a/a",
            "a/a/a/a",
            "a/a/a/a/a",
            "a/a/b",
            "a/b",
            "a/b/c",
            "a/c",
            "a/x",
            "b",
            "b/b/b",
            "b/b/c",
            "c/c/c",
            "e/f/g",
            "h/i/a",
            "x/x/x",
            "x/y",
            "z/z",
            "z/z/z",
        ],
        &Pat::S("*/*"),
        &[
            ("ignore", V::A(&[V::S("a/**")])),
            ("strictSlashes", V::B(true)),
        ],
        &["x/y", "z/z"],
        false,
    );
    check_match_outputs(
        &[
            ".a",
            ".a/a",
            ".a/a/a",
            ".a/a/a/a",
            "a",
            "a/.a",
            "a/a",
            "a/a/.a",
            "a/a/a",
            "a/a/a/a",
            "a/a/a/a/a",
            "a/a/b",
            "a/b",
            "a/b/c",
            "a/c",
            "a/x",
            "b",
            "b/b/b",
            "b/b/c",
            "c/c/c",
            "e/f/g",
            "h/i/a",
            "x/x/x",
            "x/y",
            "z/z",
            "z/z/z",
        ],
        &Pat::S("*/*/*"),
        &[
            ("ignore", V::A(&[V::S("a/**")])),
            ("strictSlashes", V::B(true)),
        ],
        &[
            "b/b/b", "b/b/c", "c/c/c", "e/f/g", "h/i/a", "x/x/x", "z/z/z",
        ],
        false,
    );
    check_match_outputs(
        &[
            ".a",
            ".a/a",
            ".a/a/a",
            ".a/a/a/a",
            "a",
            "a/.a",
            "a/a",
            "a/a/.a",
            "a/a/a",
            "a/a/a/a",
            "a/a/a/a/a",
            "a/a/b",
            "a/b",
            "a/b/c",
            "a/c",
            "a/x",
            "b",
            "b/b/b",
            "b/b/c",
            "c/c/c",
            "e/f/g",
            "h/i/a",
            "x/x/x",
            "x/y",
            "z/z",
            "z/z/z",
        ],
        &Pat::S("*/*/*/*"),
        &[
            ("ignore", V::A(&[V::S("a/**")])),
            ("strictSlashes", V::B(true)),
        ],
        &[],
        false,
    );
    check_match_outputs(
        &[
            ".a",
            ".a/a",
            ".a/a/a",
            ".a/a/a/a",
            "a",
            "a/.a",
            "a/a",
            "a/a/.a",
            "a/a/a",
            "a/a/a/a",
            "a/a/a/a/a",
            "a/a/b",
            "a/b",
            "a/b/c",
            "a/c",
            "a/x",
            "b",
            "b/b/b",
            "b/b/c",
            "c/c/c",
            "e/f/g",
            "h/i/a",
            "x/x/x",
            "x/y",
            "z/z",
            "z/z/z",
        ],
        &Pat::S("*/*/*/*/*"),
        &[
            ("ignore", V::A(&[V::S("a/**")])),
            ("strictSlashes", V::B(true)),
        ],
        &[],
        false,
    );
    check_match_outputs(
        &[
            ".a",
            ".a/a",
            ".a/a/a",
            ".a/a/a/a",
            "a",
            "a/.a",
            "a/a",
            "a/a/.a",
            "a/a/a",
            "a/a/a/a",
            "a/a/a/a/a",
            "a/a/b",
            "a/b",
            "a/b/c",
            "a/c",
            "a/x",
            "b",
            "b/b/b",
            "b/b/c",
            "c/c/c",
            "e/f/g",
            "h/i/a",
            "x/x/x",
            "x/y",
            "z/z",
            "z/z/z",
        ],
        &Pat::S("a/*"),
        &[
            ("ignore", V::A(&[V::S("a/**")])),
            ("strictSlashes", V::B(true)),
        ],
        &[],
        false,
    );
    check_match_outputs(
        &[
            ".a",
            ".a/a",
            ".a/a/a",
            ".a/a/a/a",
            "a",
            "a/.a",
            "a/a",
            "a/a/.a",
            "a/a/a",
            "a/a/a/a",
            "a/a/a/a/a",
            "a/a/b",
            "a/b",
            "a/b/c",
            "a/c",
            "a/x",
            "b",
            "b/b/b",
            "b/b/c",
            "c/c/c",
            "e/f/g",
            "h/i/a",
            "x/x/x",
            "x/y",
            "z/z",
            "z/z/z",
        ],
        &Pat::S("**/*/x"),
        &[
            ("ignore", V::A(&[V::S("a/**")])),
            ("strictSlashes", V::B(true)),
        ],
        &["x/x/x"],
        false,
    );
    check_match_outputs(
        &[
            ".a",
            ".a/a",
            ".a/a/a",
            ".a/a/a/a",
            "a",
            "a/.a",
            "a/a",
            "a/a/.a",
            "a/a/a",
            "a/a/a/a",
            "a/a/a/a/a",
            "a/a/b",
            "a/b",
            "a/b/c",
            "a/c",
            "a/x",
            "b",
            "b/b/b",
            "b/b/c",
            "c/c/c",
            "e/f/g",
            "h/i/a",
            "x/x/x",
            "x/y",
            "z/z",
            "z/z/z",
        ],
        &Pat::S("**/*/[b-z]"),
        &[
            ("ignore", V::A(&[V::S("a/**")])),
            ("strictSlashes", V::B(true)),
        ],
        &[
            "b/b/b", "b/b/c", "c/c/c", "e/f/g", "x/x/x", "x/y", "z/z", "z/z/z",
        ],
        false,
    );
    check_match_outputs(
        &[
            ".a",
            ".a/a",
            ".a/a/a",
            ".a/a/a/a",
            "a",
            "a/.a",
            "a/a",
            "a/a/.a",
            "a/a/a",
            "a/a/a/a",
            "a/a/a/a/a",
            "a/a/b",
            "a/b",
            "a/b/c",
            "a/c",
            "a/x",
            "b",
            "b/b/b",
            "b/b/c",
            "c/c/c",
            "e/f/g",
            "h/i/a",
            "x/x/x",
            "x/y",
            "z/z",
            "z/z/z",
        ],
        &Pat::S("*"),
        &[("ignore", V::S("**/a")), ("dot", V::B(true))],
        &[".a", "b"],
        false,
    );
    check_match_outputs(
        &[
            ".a",
            ".a/a",
            ".a/a/a",
            ".a/a/a/a",
            "a",
            "a/.a",
            "a/a",
            "a/a/.a",
            "a/a/a",
            "a/a/a/a",
            "a/a/a/a/a",
            "a/a/b",
            "a/b",
            "a/b/c",
            "a/c",
            "a/x",
            "b",
            "b/b/b",
            "b/b/c",
            "c/c/c",
            "e/f/g",
            "h/i/a",
            "x/x/x",
            "x/y",
            "z/z",
            "z/z/z",
        ],
        &Pat::S("*"),
        &[
            ("ignore", V::A(&[V::S("a/**")])),
            ("strictSlashes", V::B(true)),
            ("dot", V::B(true)),
        ],
        &[".a", "a", "b"],
        false,
    );
    check_match_outputs(
        &[
            ".a",
            ".a/a",
            ".a/a/a",
            ".a/a/a/a",
            "a",
            "a/.a",
            "a/a",
            "a/a/.a",
            "a/a/a",
            "a/a/a/a",
            "a/a/a/a/a",
            "a/a/b",
            "a/b",
            "a/b/c",
            "a/c",
            "a/x",
            "b",
            "b/b/b",
            "b/b/c",
            "c/c/c",
            "e/f/g",
            "h/i/a",
            "x/x/x",
            "x/y",
            "z/z",
            "z/z/z",
        ],
        &Pat::S("*/*/*/*"),
        &[
            ("ignore", V::A(&[V::S("a/**")])),
            ("strictSlashes", V::B(true)),
            ("dot", V::B(true)),
        ],
        &[".a/a/a/a"],
        false,
    );
    check_match_outputs(
        &[
            ".a",
            ".a/a",
            ".a/a/a",
            ".a/a/a/a",
            "a",
            "a/.a",
            "a/a",
            "a/a/.a",
            "a/a/a",
            "a/a/a/a",
            "a/a/a/a/a",
            "a/a/b",
            "a/b",
            "a/b/c",
            "a/c",
            "a/x",
            "b",
            "b/b/b",
            "b/b/c",
            "c/c/c",
            "e/f/g",
            "h/i/a",
            "x/x/x",
            "x/y",
            "z/z",
            "z/z/z",
        ],
        &Pat::S("*/*/*/*/*"),
        &[
            ("ignore", V::A(&[V::S("a/**")])),
            ("strictSlashes", V::B(true)),
            ("dot", V::B(true)),
        ],
        &[],
        false,
    );
    check_match_outputs(
        &[
            ".a",
            ".a/a",
            ".a/a/a",
            ".a/a/a/a",
            "a",
            "a/.a",
            "a/a",
            "a/a/.a",
            "a/a/a",
            "a/a/a/a",
            "a/a/a/a/a",
            "a/a/b",
            "a/b",
            "a/b/c",
            "a/c",
            "a/x",
            "b",
            "b/b/b",
            "b/b/c",
            "c/c/c",
            "e/f/g",
            "h/i/a",
            "x/x/x",
            "x/y",
            "z/z",
            "z/z/z",
        ],
        &Pat::S("a/*"),
        &[
            ("ignore", V::A(&[V::S("a/**")])),
            ("strictSlashes", V::B(true)),
            ("dot", V::B(true)),
        ],
        &[],
        false,
    );
    check_match_outputs(
        &[
            ".a",
            ".a/a",
            ".a/a/a",
            ".a/a/a/a",
            "a",
            "a/.a",
            "a/a",
            "a/a/.a",
            "a/a/a",
            "a/a/a/a",
            "a/a/a/a/a",
            "a/a/b",
            "a/b",
            "a/b/c",
            "a/c",
            "a/x",
            "b",
            "b/b/b",
            "b/b/c",
            "c/c/c",
            "e/f/g",
            "h/i/a",
            "x/x/x",
            "x/y",
            "z/z",
            "z/z/z",
        ],
        &Pat::S("**/*/x"),
        &[
            ("ignore", V::A(&[V::S("a/**")])),
            ("strictSlashes", V::B(true)),
            ("dot", V::B(true)),
        ],
        &["x/x/x"],
        false,
    );
    check_match_outputs(
        &["foo.js", "a/foo.js"],
        &Pat::S("**/foo.js"),
        &[],
        &["foo.js", "a/foo.js"],
        false,
    );
    check_match_outputs(
        &["foo.js", "a/foo.js"],
        &Pat::S("**/foo.js"),
        &[("dot", V::B(true))],
        &["foo.js", "a/foo.js"],
        false,
    );
    check_match_outputs(
        &["a/a", "a/b", "a/c", "a/d", "a/e", "b/a", "b/b", "b/c"],
        &Pat::S("!b/a"),
        &[
            ("ignore", V::A(&[V::S("a/**")])),
            ("strictSlashes", V::B(true)),
        ],
        &["b/b", "b/c"],
        false,
    );
    check_match_outputs(
        &["a/a", "a/b", "a/c", "a/d", "a/e", "b/a", "b/b", "b/c"],
        &Pat::S("!b/(a)"),
        &[
            ("ignore", V::A(&[V::S("a/**")])),
            ("strictSlashes", V::B(true)),
        ],
        &["b/b", "b/c"],
        false,
    );
    check_match_outputs(
        &["a/a", "a/b", "a/c", "a/d", "a/e", "b/a", "b/b", "b/c"],
        &Pat::S("!(b/(a))"),
        &[
            ("ignore", V::A(&[V::S("a/**")])),
            ("strictSlashes", V::B(true)),
        ],
        &["b/b", "b/c"],
        false,
    );
    check_match_outputs(
        &["a/a", "a/b", "a/c", "a/d", "a/e", "b/a", "b/b", "b/c"],
        &Pat::S("!(b/a)"),
        &[
            ("ignore", V::A(&[V::S("a/**")])),
            ("strictSlashes", V::B(true)),
        ],
        &["b/b", "b/c"],
        false,
    );
    check_match_outputs(
        &["a/a", "a/b", "a/c", "a/d", "a/e", "b/a", "b/b", "b/c"],
        &Pat::S("**"),
        &[],
        &["a/a", "a/b", "a/c", "a/d", "a/e", "b/a", "b/b", "b/c"],
        false,
    );
    check_match_outputs(
        &["a/a", "a/b", "a/c", "a/d", "a/e", "b/a", "b/b", "b/c"],
        &Pat::S("**"),
        &[("ignore", V::A(&[V::S("*/b"), V::S("*/a")]))],
        &["a/c", "a/d", "a/e", "b/c"],
        false,
    );
    check_match_outputs(
        &["a/a", "a/b", "a/c", "a/d", "a/e", "b/a", "b/b", "b/c"],
        &Pat::S("**"),
        &[("ignore", V::A(&[V::S("**")]))],
        &[],
        false,
    );
    check_match_outputs(
        &["a/b/c/d.md"],
        &Pat::S("*.md"),
        &[("windows", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["a/b/c/foo.md"],
        &Pat::S("*.md"),
        &[("windows", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["ab", "acb", "acb/", "acb/d/e", "x/y/acb", "x/y/acb/d"],
        &Pat::S("a?b"),
        &[("windows", V::B(true))],
        &["acb"],
        false,
    );
    check_match_outputs(
        &["a/b/c/d.md"],
        &Pat::S("*.md"),
        &[("matchBase", V::B(true)), ("windows", V::B(true))],
        &["a/b/c/d.md"],
        false,
    );
    check_match_outputs(
        &["a/b/c/foo.md"],
        &Pat::S("*.md"),
        &[("matchBase", V::B(true)), ("windows", V::B(true))],
        &["a/b/c/foo.md"],
        false,
    );
    check_match_outputs(
        &["x/y/acb", "acb/", "acb/d/e", "x/y/acb/d"],
        &Pat::S("a?b"),
        &[("matchBase", V::B(true)), ("windows", V::B(true))],
        &["x/y/acb", "acb/"],
        false,
    );
    check_match_outputs(
        &["a/b/d/e.md"],
        &Pat::S("a/b/D/*.md"),
        &[("windows", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["a/b/c/e.md"],
        &Pat::S("A/b/*/E.md"),
        &[("windows", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["a/b/c/e.md"],
        &Pat::S("A/b/C/*.MD"),
        &[("windows", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["a/b/d/e.md"],
        &Pat::S("a/b/D/*.md"),
        &[("flags", V::S("i")), ("windows", V::B(true))],
        &["a/b/d/e.md"],
        false,
    );
    check_match_outputs(
        &["a/b/c/e.md"],
        &Pat::S("A/b/*/E.md"),
        &[("flags", V::S("i")), ("windows", V::B(true))],
        &["a/b/c/e.md"],
        false,
    );
    check_match_outputs(
        &["a/b/c/e.md"],
        &Pat::S("A/b/C/*.MD"),
        &[("flags", V::S("i")), ("windows", V::B(true))],
        &["a/b/c/e.md"],
        false,
    );
    check_match_outputs(
        &["a/b/c/e.md"],
        &Pat::S("A/b/*/E.md"),
        &[("nocase", V::B(true)), ("windows", V::B(true))],
        &["a/b/c/e.md"],
        false,
    );
    check_match_outputs(
        &["a/b/c/e.md"],
        &Pat::S("A/b/C/*.MD"),
        &[("nocase", V::B(true)), ("windows", V::B(true))],
        &["a/b/c/e.md"],
        false,
    );
    check_match_outputs(
        &["a/b/c/e.md"],
        &Pat::S("A/b/C/*.md"),
        &[("nocase", V::B(true)), ("windows", V::B(true))],
        &["a/b/c/e.md"],
        false,
    );
    check_match_outputs(
        &["a/b/d/e.md"],
        &Pat::S("a/b/D/*.md"),
        &[("nocase", V::B(true)), ("windows", V::B(true))],
        &["a/b/d/e.md"],
        false,
    );
    check_match_outputs(
        &["a/b/d/e.md"],
        &Pat::S("a/b/D/*.md"),
        &[
            ("nocase", V::B(true)),
            ("flags", V::S("i")),
            ("windows", V::B(true)),
        ],
        &["a/b/d/e.md"],
        false,
    );
    check_match_outputs(
        &["a/b/c/e.md"],
        &Pat::S("A/b/*/E.md"),
        &[
            ("nocase", V::B(true)),
            ("flags", V::S("i")),
            ("windows", V::B(true)),
        ],
        &["a/b/c/e.md"],
        false,
    );
    check_match_outputs(
        &["a/b/c/e.md"],
        &Pat::S("A/b/C/*.MD"),
        &[
            ("nocase", V::B(true)),
            ("flags", V::S("i")),
            ("windows", V::B(true)),
        ],
        &["a/b/c/e.md"],
        false,
    );
    check_match_outputs(
        &["a.j.js", "a.md.js"],
        &Pat::S("*.*(j).js"),
        &[("noextglob", V::B(true)), ("windows", V::B(true))],
        &["a.j.js"],
        false,
    );
    check_match_outputs(
        &["a/z", "a/b", "a/!(z)"],
        &Pat::S("a/!(z)"),
        &[("noextglob", V::B(true)), ("windows", V::B(true))],
        &["a/!(z)"],
        false,
    );
    check_match_outputs(
        &["a/z", "a/b"],
        &Pat::S("a/!(z)"),
        &[("noextglob", V::B(true)), ("windows", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["c/a/v"],
        &Pat::S("c/!(z)/v"),
        &[("noextglob", V::B(true)), ("windows", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["c/z/v", "c/a/v"],
        &Pat::S("c/!(z)/v"),
        &[("noextglob", V::B(true)), ("windows", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["c/z/v", "c/a/v"],
        &Pat::S("c/@(z)/v"),
        &[("noextglob", V::B(true)), ("windows", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["c/z/v", "c/a/v"],
        &Pat::S("c/+(z)/v"),
        &[("noextglob", V::B(true)), ("windows", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["c/z/v", "c/a/v"],
        &Pat::S("c/*(z)/v"),
        &[("noextglob", V::B(true)), ("windows", V::B(true))],
        &["c/z/v"],
        false,
    );
    check_match_outputs(
        &["c/z/v", "z", "zf", "fz"],
        &Pat::S("?(z)"),
        &[("noextglob", V::B(true)), ("windows", V::B(true))],
        &["fz"],
        false,
    );
    check_match_outputs(
        &["c/z/v", "z", "zf", "fz"],
        &Pat::S("+(z)"),
        &[("noextglob", V::B(true)), ("windows", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["c/z/v", "z", "zf", "fz"],
        &Pat::S("*(z)"),
        &[("noextglob", V::B(true)), ("windows", V::B(true))],
        &["z", "fz"],
        false,
    );
    check_match_outputs(
        &["cz", "abz", "az"],
        &Pat::S("a@(z)"),
        &[("noextglob", V::B(true)), ("windows", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["cz", "abz", "az"],
        &Pat::S("a*@(z)"),
        &[("noextglob", V::B(true)), ("windows", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["cz", "abz", "az"],
        &Pat::S("a!(z)"),
        &[("noextglob", V::B(true)), ("windows", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["cz", "abz", "az", "azz"],
        &Pat::S("a?(z)"),
        &[("noextglob", V::B(true)), ("windows", V::B(true))],
        &["abz", "azz"],
        false,
    );
    check_match_outputs(
        &["cz", "abz", "az", "azz", "a+z"],
        &Pat::S("a+(z)"),
        &[("noextglob", V::B(true)), ("windows", V::B(true))],
        &["a+z"],
        false,
    );
    check_match_outputs(
        &["cz", "abz", "az"],
        &Pat::S("a*(z)"),
        &[("noextglob", V::B(true)), ("windows", V::B(true))],
        &["abz", "az"],
        false,
    );
    check_match_outputs(
        &["cz", "abz", "az"],
        &Pat::S("a**(z)"),
        &[("noextglob", V::B(true)), ("windows", V::B(true))],
        &["abz", "az"],
        false,
    );
    check_match_outputs(
        &["cz", "abz", "az"],
        &Pat::S("a*!(z)"),
        &[("noextglob", V::B(true)), ("windows", V::B(true))],
        &[],
        false,
    );
    check_match_outputs(
        &["abc", "/a/b/c", "\\a\\b\\c"],
        &Pat::S("\\a\\b\\c"),
        &[("windows", V::B(true))],
        &["/a/b/c"],
        false,
    );
    check_match_outputs(
        &["abc", "/a/b/c", "\\a\\b\\c"],
        &Pat::S("\\a\\b\\c"),
        &[("unescape", V::B(true)), ("windows", V::B(true))],
        &["abc", "/a/b/c"],
        false,
    );
    check_match_outputs(
        &["abc", "/a/b/c", "\\a\\b\\c"],
        &Pat::S("\\a\\b\\c"),
        &[("unescape", V::B(false)), ("windows", V::B(true))],
        &["/a/b/c"],
        false,
    );
    check_match_outputs(
        &["a/a/a", "a/b/a", "b/b/a", "c/c/a", "c/c/b"],
        &Pat::S("!**/a"),
        &[("windows", V::B(true))],
        &["c/c/b"],
        false,
    );
    check_match_outputs(
        &["a.md", "!a.md", "a.txt"],
        &Pat::S("!*.md"),
        &[("nonegate", V::B(true)), ("windows", V::B(true))],
        &["!a.md"],
        false,
    );
    check_match_outputs(
        &["!a/a/a", "!a/a", "a/b/a", "b/b/a", "!c/c/a", "!c/a"],
        &Pat::S("!**/a"),
        &[("nonegate", V::B(true)), ("windows", V::B(true))],
        &["!a/a", "!c/a"],
        false,
    );
    check_match_outputs(
        &["!*.md", ".dotfile.txt", "a/b/.dotfile"],
        &Pat::S("!*.md"),
        &[("nonegate", V::B(true)), ("windows", V::B(true))],
        &["!*.md"],
        false,
    );
    check_match_outputs(
        &["a\\b\\c.md"],
        &Pat::S("**/*.md"),
        &[("windows", V::B(true))],
        &["a/b/c.md"],
        false,
    );
    check_match_outputs(
        &["a\\b\\c.md"],
        &Pat::S("**/*.md"),
        &[("windows", V::B(false))],
        &["a\\b\\c.md"],
        false,
    );
    check_match_outputs(
        &["E:\\a\\b\\c.md"],
        &Pat::S("E:/**/*.md"),
        &[("windows", V::B(true))],
        &["E:/a/b/c.md"],
        false,
    );
    check_match_outputs(
        &["E:\\a\\b\\c.md"],
        &Pat::S("E:/**/*.md"),
        &[("windows", V::B(false))],
        &[],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("*"),
        &[("windows", V::B(true)), ("format", V::S("stripdot"))],
        &["a", "b"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("**/a/**"),
        &[("windows", V::B(true)), ("format", V::S("stripdot"))],
        &[
            "a",
            "a/a/a",
            "a/a/a/a",
            "a/a/a/a/a",
            "a/b",
            "a/x",
            "a/a",
            "a/a/b",
            "a/c",
        ],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("*/*"),
        &[("windows", V::B(true)), ("format", V::S("stripdot"))],
        &["a/b", "a/x", "z/z", "a/a", "a/c", "x/y"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("*/*/*"),
        &[("windows", V::B(true)), ("format", V::S("stripdot"))],
        &["a/a/a", "a/a/b"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("*/*/*/*"),
        &[("windows", V::B(true)), ("format", V::S("stripdot"))],
        &["a/a/a/a"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("*/*/*/*/*"),
        &[("windows", V::B(true)), ("format", V::S("stripdot"))],
        &["a/a/a/a/a"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("./*"),
        &[("windows", V::B(true)), ("format", V::S("stripdot"))],
        &["a", "b"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("./**/a/**"),
        &[("windows", V::B(true)), ("format", V::S("stripdot"))],
        &[
            "a",
            "a/a/a",
            "a/a/a/a",
            "a/a/a/a/a",
            "a/b",
            "a/x",
            "a/a",
            "a/a/b",
            "a/c",
        ],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("./a/*/a"),
        &[("windows", V::B(true)), ("format", V::S("stripdot"))],
        &["a/a/a"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("a/*"),
        &[("windows", V::B(true)), ("format", V::S("stripdot"))],
        &["a/b", "a/x", "a/a", "a/c"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("a/*/*"),
        &[("windows", V::B(true)), ("format", V::S("stripdot"))],
        &["a/a/a", "a/a/b"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("a/*/*/*"),
        &[("windows", V::B(true)), ("format", V::S("stripdot"))],
        &["a/a/a/a"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("a/*/*/*/*"),
        &[("windows", V::B(true)), ("format", V::S("stripdot"))],
        &["a/a/a/a/a"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("a/*/a"),
        &[("windows", V::B(true)), ("format", V::S("stripdot"))],
        &["a/a/a"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("*"),
        &[("windows", V::B(false)), ("format", V::S("stripdot"))],
        &["a", "b"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("**/a/**"),
        &[("windows", V::B(false)), ("format", V::S("stripdot"))],
        &[
            "a",
            "a/a/a",
            "a/a/a/a",
            "a/a/a/a/a",
            "a/b",
            "a/x",
            "a/a",
            "a/a/b",
            "a/c",
        ],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("*/*"),
        &[("windows", V::B(false)), ("format", V::S("stripdot"))],
        &["a/b", "a/x", "z/z", "a/a", "a/c", "x/y"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("*/*/*"),
        &[("windows", V::B(false)), ("format", V::S("stripdot"))],
        &["a/a/a", "a/a/b"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("*/*/*/*"),
        &[("windows", V::B(false)), ("format", V::S("stripdot"))],
        &["a/a/a/a"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("*/*/*/*/*"),
        &[("windows", V::B(false)), ("format", V::S("stripdot"))],
        &["a/a/a/a/a"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("./*"),
        &[("windows", V::B(false)), ("format", V::S("stripdot"))],
        &["a", "b"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("./**/a/**"),
        &[("windows", V::B(false)), ("format", V::S("stripdot"))],
        &[
            "a",
            "a/a/a",
            "a/a/a/a",
            "a/a/a/a/a",
            "a/b",
            "a/x",
            "a/a",
            "a/a/b",
            "a/c",
        ],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("./a/*/a"),
        &[("windows", V::B(false)), ("format", V::S("stripdot"))],
        &["a/a/a"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("a/*"),
        &[("windows", V::B(false)), ("format", V::S("stripdot"))],
        &["a/b", "a/x", "a/a", "a/c"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("a/*/*"),
        &[("windows", V::B(false)), ("format", V::S("stripdot"))],
        &["a/a/a", "a/a/b"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("a/*/*/*"),
        &[("windows", V::B(false)), ("format", V::S("stripdot"))],
        &["a/a/a/a"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("a/*/*/*/*"),
        &[("windows", V::B(false)), ("format", V::S("stripdot"))],
        &["a/a/a/a/a"],
        false,
    );
    check_match_outputs(
        &[
            "./a",
            "./a/a/a",
            "./a/a/a/a",
            "./a/a/a/a/a",
            "./a/b",
            "./a/x",
            "./z/z",
            "a",
            "a/a",
            "a/a/b",
            "a/c",
            "b",
            "x/y",
        ],
        &Pat::S("a/*/a"),
        &[("windows", V::B(false)), ("format", V::S("stripdot"))],
        &["a/a/a"],
        false,
    );
    check_match_outputs(
        &["a\\b\\c.md"],
        &Pat::S("**/*.md"),
        &[("windows", V::B(true))],
        &["a/b/c.md"],
        false,
    );
    check_match_outputs(
        &["a\\b\\c.md"],
        &Pat::S("**/*.md"),
        &[("windows", V::B(false))],
        &["a\\b\\c.md"],
        false,
    );
    check_match_outputs(
        &["E:\\a\\b\\c.md"],
        &Pat::S("E:/**/*.md"),
        &[("windows", V::B(true))],
        &["E:/a/b/c.md"],
        false,
    );
    check_match_outputs(
        &["E:\\a\\b\\c.md"],
        &Pat::S("E:/**/*.md"),
        &[("windows", V::B(false))],
        &[],
        false,
    );
    check_match_outputs(&["?", "??", "???"], &Pat::S("?"), &[], &["?"], false);
    check_match_outputs(&["?", "??", "???"], &Pat::S("??"), &[], &["??"], false);
    check_match_outputs(&["?", "??", "???"], &Pat::S("???"), &[], &["???"], false);
    check_match_outputs(
        &["?", "??", "???"],
        &Pat::S("?*"),
        &[],
        &["?", "??", "???"],
        false,
    );
    check_match_outputs(
        &["?", "??", "???"],
        &Pat::S("*?"),
        &[],
        &["?", "??", "???"],
        false,
    );
    check_match_outputs(
        &["?", "??", "???"],
        &Pat::S("?*?"),
        &[],
        &["??", "???"],
        false,
    );
    check_match_outputs(
        &["?*", "?*?", "?*?*?"],
        &Pat::S("?*"),
        &[],
        &["?*", "?*?", "?*?*?"],
        false,
    );
    check_match_outputs(
        &["?*", "?*?", "?*?*?"],
        &Pat::S("*?"),
        &[],
        &["?*", "?*?", "?*?*?"],
        false,
    );
    check_match_outputs(
        &["?*", "?*?", "?*?*?"],
        &Pat::S("?*?"),
        &[],
        &["?*", "?*?", "?*?*?"],
        false,
    );
    check_match_outputs(
        &["aaa", "aac", "abc"],
        &Pat::S("a*?c"),
        &[],
        &["aac", "abc"],
        false,
    );
    check_match_outputs(
        &["abc", "abb", "acc"],
        &Pat::S("a**?c"),
        &[],
        &["abc", "acc"],
        false,
    );
    check_match_outputs(
        &["abc", "aaaabbbbbbccccc"],
        &Pat::S("a*****?c"),
        &[],
        &["abc", "aaaabbbbbbccccc"],
        false,
    );
    check_match_outputs(
        &["a", "ab", "abc", "abcd"],
        &Pat::S("*****?"),
        &[],
        &["a", "ab", "abc", "abcd"],
        false,
    );
    check_match_outputs(
        &["a", "ab", "abc", "abcd"],
        &Pat::S("*****??"),
        &[],
        &["ab", "abc", "abcd"],
        false,
    );
    check_match_outputs(
        &["a", "ab", "abc", "abcd"],
        &Pat::S("?*****??"),
        &[],
        &["abc", "abcd"],
        false,
    );
    check_match_outputs(
        &["abc", "abb", "zzz"],
        &Pat::S("?*****?c"),
        &[],
        &["abc"],
        false,
    );
    check_match_outputs(
        &["abc", "bbb", "zzz"],
        &Pat::S("?***?****?"),
        &[],
        &["abc", "bbb", "zzz"],
        false,
    );
    check_match_outputs(
        &["abc", "bbb", "zzz"],
        &Pat::S("?***?****c"),
        &[],
        &["abc"],
        false,
    );
    check_match_outputs(&["abc"], &Pat::S("*******?"), &[], &["abc"], false);
    check_match_outputs(&["abc"], &Pat::S("*******c"), &[], &["abc"], false);
    check_match_outputs(&["abc"], &Pat::S("?***?****"), &[], &["abc"], false);
    check_match_outputs(
        &["abcdecdhjk"],
        &Pat::S("a****c**?**??*****"),
        &[],
        &["abcdecdhjk"],
        false,
    );
    check_match_outputs(
        &["abcdecdhjk"],
        &Pat::S("a**?**cd**?**??***k"),
        &[],
        &["abcdecdhjk"],
        false,
    );
    check_match_outputs(
        &["abcdecdhjk"],
        &Pat::S("a**?**cd**?**??***k**"),
        &[],
        &["abcdecdhjk"],
        false,
    );
    check_match_outputs(
        &["abcdecdhjk"],
        &Pat::S("a**?**cd**?**??k"),
        &[],
        &["abcdecdhjk"],
        false,
    );
    check_match_outputs(
        &["abcdecdhjk"],
        &Pat::S("a**?**cd**?**??k***"),
        &[],
        &["abcdecdhjk"],
        false,
    );
    check_match_outputs(
        &["abcdecdhjk"],
        &Pat::S("a*cd**?**??k"),
        &[],
        &["abcdecdhjk"],
        false,
    );
    check_match_outputs(
        &["a", "aa", "ab", "aaa", "abcdefg"],
        &Pat::S("?"),
        &[],
        &["a"],
        false,
    );
    check_match_outputs(
        &["a", "aa", "ab", "aaa", "abcdefg"],
        &Pat::S("??"),
        &[],
        &["aa", "ab"],
        false,
    );
    check_match_outputs(
        &["a", "aa", "ab", "aaa", "abcdefg"],
        &Pat::S("???"),
        &[],
        &["aaa"],
        false,
    );
    check_match_outputs(
        &["a/", "/a/", "/a/b/", "/a/b/c/", "/a/b/c/d/"],
        &Pat::S("??"),
        &[],
        &[],
        false,
    );
    check_match_outputs(
        &["a/b/c.md"],
        &Pat::S("a/?/c.md"),
        &[],
        &["a/b/c.md"],
        false,
    );
    check_match_outputs(&["a/bb/c.md"], &Pat::S("a/?/c.md"), &[], &[], false);
    check_match_outputs(
        &["a/bb/c.md"],
        &Pat::S("a/??/c.md"),
        &[],
        &["a/bb/c.md"],
        false,
    );
    check_match_outputs(&["a/bbb/c.md"], &Pat::S("a/??/c.md"), &[], &[], false);
    check_match_outputs(
        &["a/bbb/c.md"],
        &Pat::S("a/???/c.md"),
        &[],
        &["a/bbb/c.md"],
        false,
    );
    check_match_outputs(
        &["a/bbbb/c.md"],
        &Pat::S("a/????/c.md"),
        &[],
        &["a/bbbb/c.md"],
        false,
    );
    check_match_outputs(
        &["//", "a/", "/a", "/a/", "aa", "/aa", "a/a", "aaa", "/aaa"],
        &Pat::S("/?"),
        &[],
        &["/a"],
        false,
    );
    check_match_outputs(
        &["//", "a/", "/a", "/a/", "aa", "/aa", "a/a", "aaa", "/aaa"],
        &Pat::S("/??"),
        &[],
        &["/aa"],
        false,
    );
    check_match_outputs(
        &["//", "a/", "/a", "/a/", "aa", "/aa", "a/a", "aaa", "/aaa"],
        &Pat::S("/???"),
        &[],
        &["/aaa"],
        false,
    );
    check_match_outputs(
        &["//", "a/", "/a", "/a/", "aa", "/aa", "a/a", "aaa", "/aaa"],
        &Pat::S("/?/"),
        &[],
        &["/a/"],
        false,
    );
    check_match_outputs(
        &["//", "a/", "/a", "/a/", "aa", "/aa", "a/a", "aaa", "/aaa"],
        &Pat::S("??"),
        &[],
        &["aa"],
        false,
    );
    check_match_outputs(
        &["//", "a/", "/a", "/a/", "aa", "/aa", "a/a", "aaa", "/aaa"],
        &Pat::S("?/?"),
        &[],
        &["a/a"],
        false,
    );
    check_match_outputs(
        &["//", "a/", "/a", "/a/", "aa", "/aa", "a/a", "aaa", "/aaa"],
        &Pat::S("???"),
        &[],
        &["aaa"],
        false,
    );
    check_match_outputs(
        &["//", "a/", "/a", "/a/", "aa", "/aa", "a/a", "aaa", "/aaa"],
        &Pat::S("a?a"),
        &[],
        &["aaa"],
        false,
    );
    check_match_outputs(
        &["//", "a/", "/a", "/a/", "aa", "/aa", "a/a", "aaa", "/aaa"],
        &Pat::S("aa?"),
        &[],
        &["aaa"],
        false,
    );
    check_match_outputs(
        &["//", "a/", "/a", "/a/", "aa", "/aa", "a/a", "aaa", "/aaa"],
        &Pat::S("?aa"),
        &[],
        &["aaa"],
        false,
    );
    check_match_outputs(
        &["a/b.bb/c/d/efgh.ijk/e"],
        &Pat::S("a/*/?/**/e"),
        &[],
        &["a/b.bb/c/d/efgh.ijk/e"],
        false,
    );
    check_match_outputs(&["a/b/c/d/e"], &Pat::S("a/?/c/?/*/e"), &[], &[], false);
    check_match_outputs(
        &["a/b/c/d/e/e"],
        &Pat::S("a/?/c/?/*/e"),
        &[],
        &["a/b/c/d/e/e"],
        false,
    );
    check_match_outputs(
        &["a/b/c/d/efgh.ijk/e"],
        &Pat::S("a/*/?/**/e"),
        &[],
        &["a/b/c/d/efgh.ijk/e"],
        false,
    );
    check_match_outputs(
        &["a/b/c/d/efghijk/e"],
        &Pat::S("a/*/?/**/e"),
        &[],
        &["a/b/c/d/efghijk/e"],
        false,
    );
    check_match_outputs(
        &["a/b/c/d/efghijk/e"],
        &Pat::S("a/?/**/e"),
        &[],
        &["a/b/c/d/efghijk/e"],
        false,
    );
    check_match_outputs(
        &["a/b/c/d/efghijk/e"],
        &Pat::S("a/?/c/?/*/e"),
        &[],
        &["a/b/c/d/efghijk/e"],
        false,
    );
    check_match_outputs(&["a/bb/e"], &Pat::S("a/?/**/e"), &[], &[], false);
    check_match_outputs(&["a/bb/e"], &Pat::S("a/?/e"), &[], &[], false);
    check_match_outputs(
        &["a/bbb/c/d/efgh.ijk/e"],
        &Pat::S("a/*/?/**/e"),
        &[],
        &["a/bbb/c/d/efgh.ijk/e"],
        false,
    );
    check_match_outputs(
        &["a/a", "a/a/a", "a/aa/a", "a/aaa/a", "a/aaaa/a", "a/aaaaa/a"],
        &Pat::S("?/?"),
        &[],
        &["a/a"],
        false,
    );
    check_match_outputs(
        &["a/a", "a/a/a", "a/aa/a", "a/aaa/a", "a/aaaa/a", "a/aaaaa/a"],
        &Pat::S("?/???/?"),
        &[],
        &["a/aaa/a"],
        false,
    );
    check_match_outputs(
        &["a/a", "a/a/a", "a/aa/a", "a/aaa/a", "a/aaaa/a", "a/aaaaa/a"],
        &Pat::S("?/????/?"),
        &[],
        &["a/aaaa/a"],
        false,
    );
    check_match_outputs(
        &["a/a", "a/a/a", "a/aa/a", "a/aaa/a", "a/aaaa/a", "a/aaaaa/a"],
        &Pat::S("?/?????/?"),
        &[],
        &["a/aaaaa/a"],
        false,
    );
    check_match_outputs(
        &["a/a", "a/a/a", "a/aa/a", "a/aaa/a", "a/aaaa/a", "a/aaaaa/a"],
        &Pat::S("a/?"),
        &[],
        &["a/a"],
        false,
    );
    check_match_outputs(
        &["a/a", "a/a/a", "a/aa/a", "a/aaa/a", "a/aaaa/a", "a/aaaaa/a"],
        &Pat::S("a/?/a"),
        &[],
        &["a/a/a"],
        false,
    );
    check_match_outputs(
        &["a/a", "a/a/a", "a/aa/a", "a/aaa/a", "a/aaaa/a", "a/aaaaa/a"],
        &Pat::S("a/??/a"),
        &[],
        &["a/aa/a"],
        false,
    );
    check_match_outputs(
        &["a/a", "a/a/a", "a/aa/a", "a/aaa/a", "a/aaaa/a", "a/aaaaa/a"],
        &Pat::S("a/???/a"),
        &[],
        &["a/aaa/a"],
        false,
    );
    check_match_outputs(
        &["a/a", "a/a/a", "a/aa/a", "a/aaa/a", "a/aaaa/a", "a/aaaaa/a"],
        &Pat::S("a/????/a"),
        &[],
        &["a/aaaa/a"],
        false,
    );
    check_match_outputs(
        &["a/a", "a/a/a", "a/aa/a", "a/aaa/a", "a/aaaa/a", "a/aaaaa/a"],
        &Pat::S("a/????a/a"),
        &[],
        &["a/aaaaa/a"],
        false,
    );
    check_match_outputs(
        &[
            ".", ".a", "a", "aa", "a.a", "aa.a", "aaa", "aaa.a", "aaaa.a", "aaaaa",
        ],
        &Pat::S("?"),
        &[],
        &["a"],
        false,
    );
    check_match_outputs(
        &[
            ".", ".a", "a", "aa", "a.a", "aa.a", "aaa", "aaa.a", "aaaa.a", "aaaaa",
        ],
        &Pat::S(".?"),
        &[],
        &[".a"],
        false,
    );
    check_match_outputs(
        &[
            ".", ".a", "a", "aa", "a.a", "aa.a", "aaa", "aaa.a", "aaaa.a", "aaaaa",
        ],
        &Pat::S("?a"),
        &[],
        &["aa"],
        false,
    );
    check_match_outputs(
        &[
            ".", ".a", "a", "aa", "a.a", "aa.a", "aaa", "aaa.a", "aaaa.a", "aaaaa",
        ],
        &Pat::S("??"),
        &[],
        &["aa"],
        false,
    );
    check_match_outputs(
        &[
            ".", ".a", "a", "aa", "a.a", "aa.a", "aaa", "aaa.a", "aaaa.a", "aaaaa",
        ],
        &Pat::S("?a?"),
        &[],
        &["aaa"],
        false,
    );
    check_match_outputs(
        &[
            ".", ".a", "a", "aa", "a.a", "aa.a", "aaa", "aaa.a", "aaaa.a", "aaaaa",
        ],
        &Pat::S("aaa?a"),
        &[],
        &["aaa.a", "aaaaa"],
        false,
    );
    check_match_outputs(
        &[
            ".", ".a", "a", "aa", "a.a", "aa.a", "aaa", "aaa.a", "aaaa.a", "aaaaa",
        ],
        &Pat::S("a?a?a"),
        &[],
        &["aaa.a", "aaaaa"],
        false,
    );
    check_match_outputs(
        &[
            ".", ".a", "a", "aa", "a.a", "aa.a", "aaa", "aaa.a", "aaaa.a", "aaaaa",
        ],
        &Pat::S("a???a"),
        &[],
        &["aaa.a", "aaaaa"],
        false,
    );
    check_match_outputs(
        &[
            ".", ".a", "a", "aa", "a.a", "aa.a", "aaa", "aaa.a", "aaaa.a", "aaaaa",
        ],
        &Pat::S("a?????"),
        &[],
        &["aaaa.a"],
        false,
    );
    check_match_outputs(
        &[
            ".", ".a", "a", "aa", "a.a", "aa.a", ".aa", "aaa.a", "aaaa.a", "aaaaa",
        ],
        &Pat::S("?"),
        &[("dot", V::B(true))],
        &[".", "a"],
        false,
    );
    check_match_outputs(
        &[
            ".", ".a", "a", "aa", "a.a", "aa.a", ".aa", "aaa.a", "aaaa.a", "aaaaa",
        ],
        &Pat::S(".?"),
        &[("dot", V::B(true))],
        &[".a"],
        false,
    );
    check_match_outputs(
        &[
            ".", ".a", "a", "aa", "a.a", "aa.a", ".aa", "aaa.a", "aaaa.a", "aaaaa",
        ],
        &Pat::S("?a"),
        &[("dot", V::B(true))],
        &[".a", "aa"],
        false,
    );
    check_match_outputs(
        &[
            ".", ".a", "a", "aa", "a.a", "aa.a", ".aa", "aaa.a", "aaaa.a", "aaaaa",
        ],
        &Pat::S("??"),
        &[("dot", V::B(true))],
        &[".a", "aa"],
        false,
    );
    check_match_outputs(
        &[
            ".", ".a", "a", "aa", "a.a", "aa.a", ".aa", "aaa.a", "aaaa.a", "aaaaa",
        ],
        &Pat::S("?a?"),
        &[("dot", V::B(true))],
        &[".aa"],
        false,
    );
}
