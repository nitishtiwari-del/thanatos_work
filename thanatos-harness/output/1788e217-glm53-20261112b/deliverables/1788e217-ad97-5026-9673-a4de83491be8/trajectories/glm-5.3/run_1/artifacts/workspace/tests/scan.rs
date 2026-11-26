// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! The `.scan` assertions of the JavaScript test suite: `base`, `glob`,
//! `parts`, and the full scan state of `assert.deepStrictEqual(scan(p), {...})`.

mod support;

use support::{check_base, check_both, check_parts, check_state, V};

#[test]
fn scan_states() {
    check_both("foo/bar", &[], "foo/bar", "");
    check_both("foo/@bar", &[], "foo/@bar", "");
    check_both("foo/@bar\\+", &[], "foo/@bar\\+", "");
    check_both("foo/bar+", &[], "foo/bar+", "");
    check_both("foo/bar*", &[], "foo", "bar*");
    check_both("!foo", &[], "foo", "");
    check_both("*", &[], "", "*");
    check_both("**", &[], "", "**");
    check_both("**/*.md", &[], "", "**/*.md");
    check_both("**/*.min.js", &[], "", "**/*.min.js");
    check_both("**/*foo.js", &[], "", "**/*foo.js");
    check_both("**/.*", &[], "", "**/.*");
    check_both("**/d", &[], "", "**/d");
    check_both("*.*", &[], "", "*.*");
    check_both("*.js", &[], "", "*.js");
    check_both("*.md", &[], "", "*.md");
    check_both("*.min.js", &[], "", "*.min.js");
    check_both("*/*", &[], "", "*/*");
    check_both("*/*/*/*", &[], "", "*/*/*/*");
    check_both("*/*/*/e", &[], "", "*/*/*/e");
    check_both("*/b/*/e", &[], "", "*/b/*/e");
    check_both("*b", &[], "", "*b");
    check_both(".*", &[], "", ".*");
    check_both("*", &[], "", "*");
    check_both("a/**/j/**/z/*.md", &[], "a", "**/j/**/z/*.md");
    check_both("a/**/z/*.md", &[], "a", "**/z/*.md");
    check_both(
        "node_modules/*-glob/**/*.js",
        &[],
        "node_modules",
        "*-glob/**/*.js",
    );
    check_both(
        "{a/b/{c,/foo.js}/e.f.g}",
        &[],
        "",
        "{a/b/{c,/foo.js}/e.f.g}",
    );
    check_both(".a*", &[], "", ".a*");
    check_both(".b*", &[], "", ".b*");
    check_both("/*", &[], "/", "*");
    check_both("a/***", &[], "a", "***");
    check_both("a/**/b/*.{foo,bar}", &[], "a", "**/b/*.{foo,bar}");
    check_both("a/**/c/*", &[], "a", "**/c/*");
    check_both("a/**/c/*.md", &[], "a", "**/c/*.md");
    check_both("a/**/e", &[], "a", "**/e");
    check_both("a/**/j/**/z/*.md", &[], "a", "**/j/**/z/*.md");
    check_both("a/**/z/*.md", &[], "a", "**/z/*.md");
    check_both("a/**c*", &[], "a", "**c*");
    check_both("a/**c/*", &[], "a", "**c/*");
    check_both("a/*/*/e", &[], "a", "*/*/e");
    check_both("a/*/c/*.md", &[], "a", "*/c/*.md");
    check_both("a/b/**/c{d,e}/**/xyz.md", &[], "a/b", "**/c{d,e}/**/xyz.md");
    check_both("a/b/**/e", &[], "a/b", "**/e");
    check_both("a/b/*.{foo,bar}", &[], "a/b", "*.{foo,bar}");
    check_both("a/b/*/e", &[], "a/b", "*/e");
    check_both("a/b/.git/", &[], "a/b/.git/", "");
    check_both("a/b/.git/**", &[], "a/b/.git", "**");
    check_both("a/b/.{foo,bar}", &[], "a/b", ".{foo,bar}");
    check_both("a/b/c/*", &[], "a/b/c", "*");
    check_both("a/b/c/**/*.min.js", &[], "a/b/c", "**/*.min.js");
    check_both("a/b/c/*.md", &[], "a/b/c", "*.md");
    check_both("a/b/c/.*.md", &[], "a/b/c", ".*.md");
    check_both(
        "a/b/{c,.gitignore,{a,b}}/{a,b}/abc.foo.js",
        &[],
        "a/b",
        "{c,.gitignore,{a,b}}/{a,b}/abc.foo.js",
    );
    check_both("a/b/{c,/.gitignore}", &[], "a/b", "{c,/.gitignore}");
    check_both("a/b/{c,d}/", &[], "a/b", "{c,d}/");
    check_both("a/b/{c,d}/e/f.g", &[], "a/b", "{c,d}/e/f.g");
    check_both("b/*/*/*", &[], "b", "*/*/*");
    check_both(".md", &[], ".md", "");
    check_both("!*.min.js", &[], "", "*.min.js");
    check_both("!foo", &[], "foo", "");
    check_both("!foo/*.js", &[], "foo", "*.js");
    check_both("!foo/(a|b).min.js", &[], "foo", "(a|b).min.js");
    check_both("!foo/[a-b].min.js", &[], "foo", "[a-b].min.js");
    check_both("!foo/{a,b}.min.js", &[], "foo", "{a,b}.min.js");
    check_both("a/b/c/!foo", &[], "a/b/c/!foo", "");
    check_both("/a/b/!(a|b)/e.f.g/", &[], "/a/b", "!(a|b)/e.f.g/");
    check_both("/a/b/@(a|b)/e.f.g/", &[], "/a/b", "@(a|b)/e.f.g/");
    check_both("@(a|b)/e.f.g/", &[], "", "@(a|b)/e.f.g/");
    check_both("[a-c]b*", &[], "", "[a-c]b*");
    check_both("[a-j]*[^c]", &[], "", "[a-j]*[^c]");
    check_both("[a-j]*[^c]b/c", &[], "", "[a-j]*[^c]b/c");
    check_both("[a-j]*[^c]bc", &[], "", "[a-j]*[^c]bc");
    check_both("[ab][ab]", &[], "", "[ab][ab]");
    check_both("foo/[a-b].min.js", &[], "foo", "[a-b].min.js");
    check_both("?", &[], "", "?");
    check_both("?/?", &[], "", "?/?");
    check_both("??", &[], "", "??");
    check_both("???", &[], "", "???");
    check_both("?a", &[], "", "?a");
    check_both("?b", &[], "", "?b");
    check_both("a?b", &[], "", "a?b");
    check_both("a/?/c.js", &[], "a", "?/c.js");
    check_both("a/?/c.md", &[], "a", "?/c.md");
    check_both("a/?/c/?/*/f.js", &[], "a", "?/c/?/*/f.js");
    check_both("a/?/c/?/*/f.md", &[], "a", "?/c/?/*/f.md");
    check_both("a/?/c/?/e.js", &[], "a", "?/c/?/e.js");
    check_both("a/?/c/?/e.md", &[], "a", "?/c/?/e.md");
    check_both("a/?/c/???/e.js", &[], "a", "?/c/???/e.js");
    check_both("a/?/c/???/e.md", &[], "a", "?/c/???/e.md");
    check_both("a/??/c.js", &[], "a", "??/c.js");
    check_both("a/??/c.md", &[], "a", "??/c.md");
    check_both("a/???/c.js", &[], "a", "???/c.js");
    check_both("a/???/c.md", &[], "a", "???/c.md");
    check_both("a/????/c.js", &[], "a", "????/c.js");
    check_both("", &[], "", "");
    check_both(".", &[], ".", "");
    check_both("a", &[], "a", "");
    check_both(".a", &[], ".a", "");
    check_both("/a", &[], "/a", "");
    check_both("a/", &[], "a/", "");
    check_both("/a/", &[], "/a/", "");
    check_both("/a/b/c", &[], "/a/b/c", "");
    check_both("/a/b/c/", &[], "/a/b/c/", "");
    check_both("a/b/c/", &[], "a/b/c/", "");
    check_both("a.min.js", &[], "a.min.js", "");
    check_both("a/.x.md", &[], "a/.x.md", "");
    check_both("a/b/.gitignore", &[], "a/b/.gitignore", "");
    check_both("a/b/c/d.md", &[], "a/b/c/d.md", "");
    check_both("a/b/c/d.e.f/g.min.js", &[], "a/b/c/d.e.f/g.min.js", "");
    check_both("a/b/.git", &[], "a/b/.git", "");
    check_both("a/b/.git/", &[], "a/b/.git/", "");
    check_both("a/b/c", &[], "a/b/c", "");
    check_both("a/b/c.d/e.md", &[], "a/b/c.d/e.md", "");
    check_both("a/b/c.md", &[], "a/b/c.md", "");
    check_both("a/b/c.min.js", &[], "a/b/c.min.js", "");
    check_both("a/b/git/", &[], "a/b/git/", "");
    check_both("aa", &[], "aa", "");
    check_both("ab", &[], "ab", "");
    check_both("bb", &[], "bb", "");
    check_both("c.md", &[], "c.md", "");
    check_both("foo", &[], "foo", "");
    check_both("/a/b/{c,/foo.js}/e.f.g/", &[], "/a/b", "{c,/foo.js}/e.f.g/");
    check_both(
        "{a/b/c.js,/a/b/{c,/foo.js}/e.f.g/}",
        &[],
        "",
        "{a/b/c.js,/a/b/{c,/foo.js}/e.f.g/}",
    );
    check_both("/a/b/{c,d}/", &[], "/a/b", "{c,d}/");
    check_both("/a/b/{c,d}/*.js", &[], "/a/b", "{c,d}/*.js");
    check_both("/a/b/{c,d}/*.min.js", &[], "/a/b", "{c,d}/*.min.js");
    check_both("/a/b/{c,d}/e.f.g/", &[], "/a/b", "{c,d}/e.f.g/");
    check_both("{.,*}", &[], "", "{.,*}");
    check_both("a/b/.{c,.gitignore}", &[], "a/b", ".{c,.gitignore}");
    check_both("a/b/.{c,/.gitignore}", &[], "a/b", ".{c,/.gitignore}");
    check_both("a/b/.{foo,bar}", &[], "a/b", ".{foo,bar}");
    check_both("a/b/{c,.gitignore}", &[], "a/b", "{c,.gitignore}");
    check_both("a/b/{c,/.gitignore}", &[], "a/b", "{c,/.gitignore}");
    check_both("a/b/{c,/gitignore}", &[], "a/b", "{c,/gitignore}");
    check_both("a/b/{c,d}", &[], "a/b", "{c,d}");
    check_both("a/b/{c,./d}/e/f.g", &[], "a/b", "{c,./d}/e/f.g");
    check_both("a/b/{c,./d}/e/f.min.g", &[], "a/b", "{c,./d}/e/f.min.g");
    check_both(
        "a/b/{c,.gitignore,{a,./b}}/{a,b}/abc.foo.js",
        &[],
        "a/b",
        "{c,.gitignore,{a,./b}}/{a,b}/abc.foo.js",
    );
    check_both(
        "a/b/{c,.gitignore,{a,b}}/{a,b}/*.foo.js",
        &[],
        "a/b",
        "{c,.gitignore,{a,b}}/{a,b}/*.foo.js",
    );
    check_both(
        "a/b/{c,.gitignore,{a,b}}/{a,b}/abc.foo.js",
        &[],
        "a/b",
        "{c,.gitignore,{a,b}}/{a,b}/abc.foo.js",
    );
    check_both("a/b/{c,/d}/e/f.g", &[], "a/b", "{c,/d}/e/f.g");
    check_both("a/b/{c,/d}/e/f.min.g", &[], "a/b", "{c,/d}/e/f.min.g");
    check_both("a/b/{c,d}/", &[], "a/b", "{c,d}/");
    check_both("a/b/{c,d}/*.js", &[], "a/b", "{c,d}/*.js");
    check_both("a/b/{c,d}/*.min.js", &[], "a/b", "{c,d}/*.min.js");
    check_both("a/b/{c,d}/e.f.g/", &[], "a/b", "{c,d}/e.f.g/");
    check_both("a/b/{c,d}/e/f.g", &[], "a/b", "{c,d}/e/f.g");
    check_both("a/b/{c,d}/e/f.min.g", &[], "a/b", "{c,d}/e/f.min.g");
    check_both("foo/{a,b}.min.js", &[], "foo", "{a,b}.min.js");
    check_base("./(a|b)", &[], "");
    check_base(".", &[], ".");
    check_base(".*", &[], "");
    check_base("/.*", &[], "/");
    check_base("/.*/", &[], "/");
    check_base("a/.*/b", &[], "a");
    check_base("a*/.*/b", &[], "");
    check_base("*/a/b/c", &[], "");
    check_base("*", &[], "");
    check_base("*/", &[], "");
    check_base("*/*", &[], "");
    check_base("*/*/", &[], "");
    check_base("**", &[], "");
    check_base("**/", &[], "");
    check_base("**/*", &[], "");
    check_base("**/*/", &[], "");
    check_base("/*.js", &[], "/");
    check_base("*.js", &[], "");
    check_base("**/*.js", &[], "");
    check_base("/root/path/to/*.js", &[], "/root/path/to");
    check_base("[a-z]", &[], "");
    check_base("chapter/foo [bar]/", &[], "chapter");
    check_base("path/!/foo", &[], "path/!/foo");
    check_base("path/!/foo/", &[], "path/!/foo/");
    check_base("path/!subdir/foo.js", &[], "path/!subdir/foo.js");
    check_base("path/**/*", &[], "path");
    check_base("path/**/subdir/foo.*", &[], "path");
    check_base("path/*/foo", &[], "path");
    check_base("path/*/foo/", &[], "path");
    check_base("path/+/foo", &[], "path/+/foo");
    check_base("path/+/foo/", &[], "path/+/foo/");
    check_base("path/?/foo", &[], "path");
    check_base("path/?/foo/", &[], "path");
    check_base("path/@/foo", &[], "path/@/foo");
    check_base("path/@/foo/", &[], "path/@/foo/");
    check_base("path/[a-z]", &[], "path");
    check_base("path/subdir/**/foo.js", &[], "path/subdir");
    check_base("path/to/*.js", &[], "path/to");
    check_base("path/\\*\\*/subdir/foo.*", &[], "path/\\*\\*/subdir");
    check_base("path/\\[\\*\\]/subdir/foo.*", &[], "path/\\[\\*\\]/subdir");
    check_base(
        "path/\\[foo bar\\]/subdir/foo.*",
        &[],
        "path/\\[foo bar\\]/subdir",
    );
    check_base("path/\\[bar]/", &[], "path/\\[bar]/");
    check_base("path/\\[bar]", &[], "path/\\[bar]");
    check_base("[bar]", &[], "");
    check_base("[bar]/", &[], "");
    check_base("./\\[bar]", &[], "\\[bar]");
    check_base("\\[bar]/", &[], "\\[bar]/");
    check_base("\\[bar\\]/", &[], "\\[bar\\]/");
    check_base("[bar\\]/", &[], "[bar\\]/");
    check_base("path/foo \\[bar]/", &[], "path/foo \\[bar]/");
    check_base("\\[bar]", &[], "\\[bar]");
    check_base("[bar\\]", &[], "[bar\\]");
    check_base("path", &[], "path");
    check_base("path/foo", &[], "path/foo");
    check_base("path/foo/", &[], "path/foo/");
    check_base("path/foo/bar.js", &[], "path/foo/bar.js");
    check_base("js/*.js", &[], "js");
    check_base("js/**/test/*.js", &[], "js");
    check_base("js/test/wow.js", &[], "js/test/wow.js");
    check_base("js/t[a-z]st}/*.js", &[], "js");
    check_base("js/t+(wo|est)/*.js", &[], "js");
    check_base("(a|b)", &[], "");
    check_base("foo/(a|b)", &[], "foo");
    check_base("/(a|b)", &[], "/");
    check_base("a/(b c)", &[], "a");
    check_base("foo/(b c)/baz", &[], "foo");
    check_base("a/(b c)/", &[], "a");
    check_base("a/(b c)/d", &[], "a");
    check_base("a/(b c)", &[("noparen", V::B(true))], "a/(b c)");
    check_base("a/(b c)/", &[("noparen", V::B(true))], "a/(b c)/");
    check_base("a/(b c)/d", &[("noparen", V::B(true))], "a/(b c)/d");
    check_base("foo/(b c)/baz", &[("noparen", V::B(true))], "foo/(b c)/baz");
    check_base(
        "path/(foo bar)/subdir/foo.*",
        &[("noparen", V::B(true))],
        "path/(foo bar)/subdir",
    );
    check_base("a/\\(b c)", &[], "a/\\(b c)");
    check_base("a/\\+\\(b c)/foo", &[], "a/\\+\\(b c)/foo");
    check_base("js/t(wo|est)/*.js", &[], "js");
    check_base("js/t/(wo|est)/*.js", &[], "js/t");
    check_base("path/(foo bar)/subdir/foo.*", &[], "path");
    check_base("path/(foo/bar|baz)", &[], "path");
    check_base("path/(foo/bar|baz)/", &[], "path");
    check_base("path/(to|from)", &[], "path");
    check_base("path/\\(foo/bar|baz)/", &[], "path/\\(foo/bar|baz)/");
    check_base("path/\\*(a|b)", &[], "path");
    check_base("path/\\*(a|b)/subdir/foo.*", &[], "path");
    check_base("path/\\*/(a|b)/subdir/foo.*", &[], "path/\\*");
    check_base(
        "path/\\*\\(a\\|b\\)/subdir/foo.*",
        &[],
        "path/\\*\\(a\\|b\\)/subdir",
    );
    check_base("C:\\path\\*.js", &[], "C:\\path\\*.js");
    check_base("C:\\\\path\\\\*.js", &[], "");
    check_base("C:\\\\path\\*.js", &[], "C:\\\\path\\*.js");
    check_base("path/!(to|from)", &[], "path");
    check_base("path/*(to|from)", &[], "path");
    check_base("path/+(to|from)", &[], "path");
    check_base("path/?(to|from)", &[], "path");
    check_base("path/@(to|from)", &[], "path");
    check_base("path/foo[a\\/]/", &[("unescape", V::B(true))], "path");
    check_base(
        "path/foo\\[a\\/]/",
        &[("unescape", V::B(true))],
        "path/foo[a\\/]/",
    );
    check_base("foo[a\\/]", &[("unescape", V::B(true))], "");
    check_base("foo\\[a\\/]", &[("unescape", V::B(true))], "foo[a\\/]");
    check_base("path/{to,from}", &[], "path");
    check_base("path/{foo,bar}/", &[], "path");
    check_base("js/{src,test}/*.js", &[], "js");
    check_base("{a,b}", &[], "");
    check_base("/{a,b}", &[], "/");
    check_base("/{a,b}/", &[], "/");
    check_base("js/test{0..9}/*.js", &[], "js");
    check_base(
        "path/{,/,bar/baz,qux}/",
        &[("unescape", V::B(true))],
        "path",
    );
    check_base(
        "path/\\{,/,bar/baz,qux}/",
        &[("unescape", V::B(true))],
        "path/{,/,bar/baz,qux}/",
    );
    check_base(
        "path/\\{,/,bar/baz,qux\\}/",
        &[("unescape", V::B(true))],
        "path/{,/,bar/baz,qux}/",
    );
    check_base("/{,/,bar/baz,qux}/", &[("unescape", V::B(true))], "/");
    check_base(
        "/\\{,/,bar/baz,qux}/",
        &[("unescape", V::B(true))],
        "/{,/,bar/baz,qux}/",
    );
    check_base("{,/,bar/baz,qux}", &[("unescape", V::B(true))], "");
    check_base(
        "\\{,/,bar/baz,qux\\}",
        &[("unescape", V::B(true))],
        "{,/,bar/baz,qux}",
    );
    check_base(
        "\\{,/,bar/baz,qux}/",
        &[("unescape", V::B(true))],
        "{,/,bar/baz,qux}/",
    );
    check_base(
        "\\{../,./,\\{bar,/baz},qux}",
        &[("unescape", V::B(true))],
        "{../,./,{bar,/baz},qux}",
    );
    check_base(
        "\\{../,./,\\{bar,/baz},qux}/",
        &[("unescape", V::B(true))],
        "{../,./,{bar,/baz},qux}/",
    );
    check_base(
        "path/\\{,/,bar/{baz,qux}}/",
        &[("unescape", V::B(true))],
        "path/{,/,bar/{baz,qux}}/",
    );
    check_base(
        "path/\\{../,./,\\{bar,/baz},qux}/",
        &[("unescape", V::B(true))],
        "path/{../,./,{bar,/baz},qux}/",
    );
    check_base(
        "path/\\{../,./,\\{bar,/baz},qux}/",
        &[("unescape", V::B(true))],
        "path/{../,./,{bar,/baz},qux}/",
    );
    check_base(
        "path/\\{../,./,{bar,/baz},qux}/",
        &[("unescape", V::B(true))],
        "path/{../,./,{bar,/baz},qux}/",
    );
    check_base(
        "path/{,/,bar/\\{baz,qux}}/",
        &[("unescape", V::B(true))],
        "path",
    );
    check_base("\\{foo,bar\\}", &[("unescape", V::B(true))], "{foo,bar}");
    check_base("\\{foo,bar\\}/", &[("unescape", V::B(true))], "{foo,bar}/");
    check_base("\\{foo,bar}/", &[("unescape", V::B(true))], "{foo,bar}/");
    check_base(
        "path/\\{foo,bar}/",
        &[("unescape", V::B(true))],
        "path/{foo,bar}/",
    );
    check_base("one/{foo,bar}/**/{baz,qux}/*.txt", &[], "one");
    check_base("two/baz/**/{abc,xyz}/*.js", &[], "two/baz");
    check_base("foo/{bar,baz}/**/aaa/{bbb,ccc}", &[], "foo");
    check_state("./foo/bar/*.js", &[], "{\"input\": \"./foo/bar/*.js\", \"prefix\": \"./\", \"start\": 2, \"base\": \"foo/bar\", \"glob\": \"*.js\", \"isBrace\": false, \"isBracket\": false, \"isGlob\": true, \"isGlobstar\": false, \"isExtglob\": false, \"negated\": false, \"negatedExtglob\": false}");
    check_state("foo/{a,b,c}/*.js", &[("scanToEnd", V::B(true))], "{\"input\": \"foo/{a,b,c}/*.js\", \"prefix\": \"\", \"start\": 0, \"base\": \"foo\", \"glob\": \"{a,b,c}/*.js\", \"isBrace\": true, \"isBracket\": false, \"isGlob\": true, \"isGlobstar\": false, \"isExtglob\": false, \"negated\": false, \"negatedExtglob\": false}");
    check_state("./foo/**/*.js", &[("scanToEnd", V::B(true))], "{\"input\": \"./foo/**/*.js\", \"prefix\": \"./\", \"start\": 2, \"base\": \"foo\", \"glob\": \"**/*.js\", \"isBrace\": false, \"isBracket\": false, \"isGlob\": true, \"isGlobstar\": true, \"isExtglob\": false, \"negated\": false, \"negatedExtglob\": false}");
    check_state("./foo/@(foo)/*.js", &[], "{\"input\": \"./foo/@(foo)/*.js\", \"prefix\": \"./\", \"start\": 2, \"base\": \"foo\", \"glob\": \"@(foo)/*.js\", \"isBrace\": false, \"isBracket\": false, \"isGlob\": true, \"isGlobstar\": false, \"isExtglob\": true, \"negated\": false, \"negatedExtglob\": false}");
    check_state("./foo/@(bar)/**/*.js", &[("parts", V::B(true))], "{\"input\": \"./foo/@(bar)/**/*.js\", \"prefix\": \"./\", \"start\": 2, \"base\": \"foo\", \"glob\": \"@(bar)/**/*.js\", \"isBrace\": false, \"isBracket\": false, \"isGlob\": true, \"isGlobstar\": true, \"isExtglob\": true, \"negated\": false, \"negatedExtglob\": false, \"slashes\": [1, 5, 12, 15], \"parts\": [\"foo\", \"@(bar)\", \"**\", \"*.js\"]}");
    check_state("!foo/bar/*.js", &[], "{\"input\": \"!foo/bar/*.js\", \"prefix\": \"!\", \"start\": 1, \"base\": \"foo/bar\", \"glob\": \"*.js\", \"isBrace\": false, \"isBracket\": false, \"isGlob\": true, \"isGlobstar\": false, \"isExtglob\": false, \"negated\": true, \"negatedExtglob\": false}");
    check_state("!(foo)*", &[], "{\"input\": \"!(foo)*\", \"prefix\": \"\", \"start\": 0, \"base\": \"\", \"glob\": \"!(foo)*\", \"isBrace\": false, \"isBracket\": false, \"isGlob\": true, \"isGlobstar\": false, \"isExtglob\": true, \"negated\": false, \"negatedExtglob\": true}");
    check_state("!(foo)", &[], "{\"input\": \"!(foo)\", \"prefix\": \"\", \"start\": 0, \"base\": \"\", \"glob\": \"!(foo)\", \"isBrace\": false, \"isBracket\": false, \"isGlob\": true, \"isGlobstar\": false, \"isExtglob\": true, \"negated\": false, \"negatedExtglob\": true}");
    check_state("test/!(foo)/*", &[], "{\"input\": \"test/!(foo)/*\", \"prefix\": \"\", \"start\": 0, \"base\": \"test\", \"glob\": \"!(foo)/*\", \"isBrace\": false, \"isBracket\": false, \"isGlob\": true, \"isGlobstar\": false, \"isExtglob\": true, \"negated\": false, \"negatedExtglob\": false}");
    check_state("./!foo/bar/*.js", &[], "{\"input\": \"./!foo/bar/*.js\", \"prefix\": \"./!\", \"start\": 3, \"base\": \"foo/bar\", \"glob\": \"*.js\", \"isBrace\": false, \"isBracket\": false, \"isGlob\": true, \"isGlobstar\": false, \"isExtglob\": false, \"negated\": true, \"negatedExtglob\": false}");
    check_state("!./foo/bar/*.js", &[], "{\"input\": \"!./foo/bar/*.js\", \"prefix\": \"!./\", \"start\": 3, \"base\": \"foo/bar\", \"glob\": \"*.js\", \"isBrace\": false, \"isBracket\": false, \"isGlob\": true, \"isGlobstar\": false, \"isExtglob\": false, \"negated\": true, \"negatedExtglob\": false}");
    check_state("./foo/bar/*.js", &[("noext", V::B(true))], "{\"input\": \"./foo/bar/*.js\", \"prefix\": \"./\", \"start\": 2, \"base\": \"foo/bar/*.js\", \"glob\": \"\", \"isBrace\": false, \"isBracket\": false, \"isGlob\": false, \"isGlobstar\": false, \"isExtglob\": false, \"negated\": false, \"negatedExtglob\": false}");
    check_state("!foo/bar/*.js", &[("nonegate", V::B(true))], "{\"input\": \"!foo/bar/*.js\", \"prefix\": \"\", \"start\": 0, \"base\": \"!foo/bar\", \"glob\": \"*.js\", \"isBrace\": false, \"isBracket\": false, \"isGlob\": true, \"isGlobstar\": false, \"isExtglob\": false, \"negated\": false, \"negatedExtglob\": false}");
}

#[test]
fn scan_parts() {
    check_parts("/", &[("tokens", V::B(true))], &["", ""]);
    check_parts("/a/b", &[("tokens", V::B(true))], &["", "a", "b"]);
    check_parts("!foo", &[("tokens", V::B(true))], &["foo"]);
    check_parts("./!a/b", &[("tokens", V::B(true))], &["a", "b"]);
    check_parts("a/b/*/c", &[("tokens", V::B(true))], &["a", "b", "*", "c"]);
    check_parts("", &[], &[""]);
    check_parts("*", &[], &["*"]);
    check_parts(".*", &[], &[".*"]);
    check_parts("**", &[], &["**"]);
    check_parts("foo", &[], &["foo"]);
    check_parts("!foo", &[], &["foo"]);
    check_parts("foo*", &[], &["foo*"]);
    check_parts("{1..9}", &[], &["{1..9}"]);
    check_parts("c!(.)z", &[], &["c!(.)z"]);
    check_parts("(b|a).(a)", &[], &["(b|a).(a)"]);
    check_parts("+(a|b\\[)*", &[], &["+(a|b\\[)*"]);
    check_parts("@(a|b).md", &[], &["@(a|b).md"]);
    check_parts("(a/b)", &[], &["(a/b)"]);
    check_parts("(a\\b)", &[], &["(a\\b)"]);
    check_parts("foo\\[a\\/]", &[], &["foo\\[a\\/]"]);
    check_parts("foo[/]bar", &[], &["foo[/]bar"]);
    check_parts("/", &[], &["", ""]);
    check_parts("/*", &[], &["", "*"]);
    check_parts("/a", &[], &["", "a"]);
    check_parts("/a/b", &[], &["", "a", "b"]);
    check_parts("/a/b/", &[], &["", "a", "b", ""]);
    check_parts("*/", &[], &["*", ""]);
    check_parts("./", &[], &[""]);
    check_parts(
        "/dev\\/@(tcp|udp)\\/*\\/*",
        &[],
        &["", "dev\\/@(tcp|udp)\\/*\\/*"],
    );
    check_parts("!(!(bar)/baz)", &[], &["!(!(bar)/baz)"]);
    check_parts("(!(b/a))", &[], &["(!(b/a))"]);
    check_parts("a/((b)/c)/d", &[], &["a", "((b)/c)", "d"]);
    check_parts("a/(b\\)/c)/d", &[], &["a", "(b\\)/c)", "d"]);
    check_parts("(a|b)/c", &[], &["(a|b)", "c"]);
    check_parts(
        "./directory/(a|b)/*.js",
        &[],
        &["directory", "(a|b)", "*.js"],
    );
    check_parts("a/@(!(b)/c)/*.js", &[], &["a", "@(!(b)/c)", "*.js"]);
    check_parts("./foo", &[], &["foo"]);
    check_parts("../foo", &[], &["..", "foo"]);
    check_parts("foo/bar", &[], &["foo", "bar"]);
    check_parts("foo/*", &[], &["foo", "*"]);
    check_parts("foo/**", &[], &["foo", "**"]);
    check_parts("foo/**/*", &[], &["foo", "**", "*"]);
    check_parts("フォルダ/**/*", &[], &["フォルダ", "**", "*"]);
    check_parts("foo/!(abc)", &[], &["foo", "!(abc)"]);
    check_parts("c/!(z)/v", &[], &["c", "!(z)", "v"]);
    check_parts("c/@(z)/v", &[], &["c", "@(z)", "v"]);
    check_parts("foo/(bar|baz)", &[], &["foo", "(bar|baz)"]);
    check_parts("foo/(bar|baz)*", &[], &["foo", "(bar|baz)*"]);
    check_parts("**/*(W*, *)*", &[], &["**", "*(W*, *)*"]);
    check_parts("a/**@(/x|/z)/*.md", &[], &["a", "**@(/x|/z)", "*.md"]);
    check_parts("foo/(bar|baz)/*.js", &[], &["foo", "(bar|baz)", "*.js"]);
    check_parts(
        "XXX/*/*/12/*/*/m/*/*",
        &[],
        &["XXX", "*", "*", "12", "*", "*", "m", "*", "*"],
    );
    check_parts("foo/\\\"**\\\"/bar", &[], &["foo", "\\\"**\\\"", "bar"]);
    check_parts("[0-9]/[0-9]", &[], &["[0-9]", "[0-9]"]);
    check_parts("foo/[0-9]/[0-9]", &[], &["foo", "[0-9]", "[0-9]"]);
    check_parts("foo[0-9]/bar[0-9]", &[], &["foo[0-9]", "bar[0-9]"]);
}
