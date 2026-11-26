// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/api.scan.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_get_the_base_and_glob_from_a_pattern() {
    assert_eq!(
        base_and_glob("foo/bar", "{}"),
        ("foo/bar".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("foo/@bar", "{}"),
        ("foo/@bar".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("foo/@bar\\+", "{}"),
        ("foo/@bar\\+".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("foo/bar+", "{}"),
        ("foo/bar+".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("foo/bar*", "{}"),
        ("foo".to_string(), "bar*".to_string())
    );
}

#[test]
fn should_handle_leading() {
    assert_scan(
        "./foo/bar/*.js",
        "{}",
        r#"{"input":"./foo/bar/*.js","prefix":"./","start":2,"base":"foo/bar","glob":"*.js","isBrace":false,"isBracket":false,"isGlob":true,"isGlobstar":false,"isExtglob":false,"negated":false,"negatedExtglob":false}"#,
    );
}

#[test]
fn should_detect_braces() {
    assert_scan(
        "foo/{a,b,c}/*.js",
        r#"{"scanToEnd":true}"#,
        r#"{"input":"foo/{a,b,c}/*.js","prefix":"","start":0,"base":"foo","glob":"{a,b,c}/*.js","isBrace":true,"isBracket":false,"isGlob":true,"isGlobstar":false,"isExtglob":false,"negated":false,"negatedExtglob":false}"#,
    );
}

#[test]
fn should_detect_globstars() {
    assert_scan(
        "./foo/**/*.js",
        r#"{"scanToEnd":true}"#,
        r#"{"input":"./foo/**/*.js","prefix":"./","start":2,"base":"foo","glob":"**/*.js","isBrace":false,"isBracket":false,"isGlob":true,"isGlobstar":true,"isExtglob":false,"negated":false,"negatedExtglob":false}"#,
    );
}

#[test]
fn should_detect_extglobs() {
    assert_scan(
        "./foo/@(foo)/*.js",
        "{}",
        r#"{"input":"./foo/@(foo)/*.js","prefix":"./","start":2,"base":"foo","glob":"@(foo)/*.js","isBrace":false,"isBracket":false,"isGlob":true,"isGlobstar":false,"isExtglob":true,"negated":false,"negatedExtglob":false}"#,
    );
}

#[test]
fn should_detect_extglobs_and_globstars() {
    assert_scan(
        "./foo/@(bar)/**/*.js",
        r#"{"parts":true}"#,
        r#"{"input":"./foo/@(bar)/**/*.js","prefix":"./","start":2,"base":"foo","glob":"@(bar)/**/*.js","isBrace":false,"isBracket":false,"isGlob":true,"isGlobstar":true,"isExtglob":true,"negated":false,"negatedExtglob":false,"slashes":[1,5,12,15],"parts":["foo","@(bar)","**","*.js"]}"#,
    );
}

#[test]
fn should_handle_leading_2() {
    assert_scan(
        "!foo/bar/*.js",
        "{}",
        r#"{"input":"!foo/bar/*.js","prefix":"!","start":1,"base":"foo/bar","glob":"*.js","isBrace":false,"isBracket":false,"isGlob":true,"isGlobstar":false,"isExtglob":false,"negated":true,"negatedExtglob":false}"#,
    );
}

#[test]
fn should_detect_negated_extglobs_at_the_begining() {
    assert_scan(
        "!(foo)*",
        "{}",
        r#"{"input":"!(foo)*","prefix":"","start":0,"base":"","glob":"!(foo)*","isBrace":false,"isBracket":false,"isGlob":true,"isGlobstar":false,"isExtglob":true,"negated":false,"negatedExtglob":true}"#,
    );
    assert_scan(
        "!(foo)",
        "{}",
        r#"{"input":"!(foo)","prefix":"","start":0,"base":"","glob":"!(foo)","isBrace":false,"isBracket":false,"isGlob":true,"isGlobstar":false,"isExtglob":true,"negated":false,"negatedExtglob":true}"#,
    );
}

#[test]
fn should_not_detect_negated_extglobs_in_the_middle() {
    assert_scan(
        "test/!(foo)/*",
        "{}",
        r#"{"input":"test/!(foo)/*","prefix":"","start":0,"base":"test","glob":"!(foo)/*","isBrace":false,"isBracket":false,"isGlob":true,"isGlobstar":false,"isExtglob":true,"negated":false,"negatedExtglob":false}"#,
    );
}

#[test]
fn should_handle_leading_when_negated() {
    assert_scan(
        "./!foo/bar/*.js",
        "{}",
        r#"{"input":"./!foo/bar/*.js","prefix":"./!","start":3,"base":"foo/bar","glob":"*.js","isBrace":false,"isBracket":false,"isGlob":true,"isGlobstar":false,"isExtglob":false,"negated":true,"negatedExtglob":false}"#,
    );
    assert_scan(
        "!./foo/bar/*.js",
        "{}",
        r#"{"input":"!./foo/bar/*.js","prefix":"!./","start":3,"base":"foo/bar","glob":"*.js","isBrace":false,"isBracket":false,"isGlob":true,"isGlobstar":false,"isExtglob":false,"negated":true,"negatedExtglob":false}"#,
    );
}

#[test]
fn should_recognize_leading() {
    assert_eq!(base("./(a|b)", "{}"), "");
}

#[test]
fn should_strip_glob_magic_to_return_base_path() {
    assert_eq!(base(".", "{}"), ".");
    assert_eq!(base(".*", "{}"), "");
    assert_eq!(base("/.*", "{}"), "/");
    assert_eq!(base("/.*/", "{}"), "/");
    assert_eq!(base("a/.*/b", "{}"), "a");
    assert_eq!(base("a*/.*/b", "{}"), "");
    assert_eq!(base("*/a/b/c", "{}"), "");
    assert_eq!(base("*", "{}"), "");
    assert_eq!(base("*/", "{}"), "");
    assert_eq!(base("*/*", "{}"), "");
    assert_eq!(base("*/*/", "{}"), "");
    assert_eq!(base("**", "{}"), "");
    assert_eq!(base("**/", "{}"), "");
    assert_eq!(base("**/*", "{}"), "");
    assert_eq!(base("**/*/", "{}"), "");
    assert_eq!(base("/*.js", "{}"), "/");
    assert_eq!(base("*.js", "{}"), "");
    assert_eq!(base("**/*.js", "{}"), "");
    assert_eq!(base("/root/path/to/*.js", "{}"), "/root/path/to");
    assert_eq!(base("[a-z]", "{}"), "");
    assert_eq!(base("chapter/foo [bar]/", "{}"), "chapter");
    assert_eq!(base("path/!/foo", "{}"), "path/!/foo");
    assert_eq!(base("path/!/foo/", "{}"), "path/!/foo/");
    assert_eq!(base("path/!subdir/foo.js", "{}"), "path/!subdir/foo.js");
    assert_eq!(base("path/**/*", "{}"), "path");
    assert_eq!(base("path/**/subdir/foo.*", "{}"), "path");
    assert_eq!(base("path/*/foo", "{}"), "path");
    assert_eq!(base("path/*/foo/", "{}"), "path");
    assert_eq!(base("path/+/foo", "{}"), "path/+/foo");
    assert_eq!(base("path/+/foo/", "{}"), "path/+/foo/");
    assert_eq!(base("path/?/foo", "{}"), "path");
    assert_eq!(base("path/?/foo/", "{}"), "path");
    assert_eq!(base("path/@/foo", "{}"), "path/@/foo");
    assert_eq!(base("path/@/foo/", "{}"), "path/@/foo/");
    assert_eq!(base("path/[a-z]", "{}"), "path");
    assert_eq!(base("path/subdir/**/foo.js", "{}"), "path/subdir");
    assert_eq!(base("path/to/*.js", "{}"), "path/to");
}

#[test]
fn should_respect_escaped_characters() {
    assert_eq!(base("path/\\*\\*/subdir/foo.*", "{}"), "path/\\*\\*/subdir");
    assert_eq!(
        base("path/\\[\\*\\]/subdir/foo.*", "{}"),
        "path/\\[\\*\\]/subdir"
    );
    assert_eq!(
        base("path/\\[foo bar\\]/subdir/foo.*", "{}"),
        "path/\\[foo bar\\]/subdir"
    );
    assert_eq!(base("path/\\[bar]/", "{}"), "path/\\[bar]/");
    assert_eq!(base("path/\\[bar]", "{}"), "path/\\[bar]");
    assert_eq!(base("[bar]", "{}"), "");
    assert_eq!(base("[bar]/", "{}"), "");
    assert_eq!(base("./\\[bar]", "{}"), "\\[bar]");
    assert_eq!(base("\\[bar]/", "{}"), "\\[bar]/");
    assert_eq!(base("\\[bar\\]/", "{}"), "\\[bar\\]/");
    assert_eq!(base("[bar\\]/", "{}"), "[bar\\]/");
    assert_eq!(base("path/foo \\[bar]/", "{}"), "path/foo \\[bar]/");
    assert_eq!(base("\\[bar]", "{}"), "\\[bar]");
    assert_eq!(base("[bar\\]", "{}"), "[bar\\]");
}

#[test]
fn should_return_full_non_glob_paths() {
    assert_eq!(base("path", "{}"), "path");
    assert_eq!(base("path/foo", "{}"), "path/foo");
    assert_eq!(base("path/foo/", "{}"), "path/foo/");
    assert_eq!(base("path/foo/bar.js", "{}"), "path/foo/bar.js");
}

#[test]
fn should_not_return_glob_when_noext_is_true() {
    assert_scan(
        "./foo/bar/*.js",
        r#"{"noext":true}"#,
        r#"{"input":"./foo/bar/*.js","prefix":"./","start":2,"base":"foo/bar/*.js","glob":"","isBrace":false,"isBracket":false,"isGlob":false,"isGlobstar":false,"isExtglob":false,"negated":false,"negatedExtglob":false}"#,
    );
}

#[test]
fn should_respect_nonegate_opts() {
    assert_scan(
        "!foo/bar/*.js",
        r#"{"nonegate":true}"#,
        r#"{"input":"!foo/bar/*.js","prefix":"","start":0,"base":"!foo/bar","glob":"*.js","isBrace":false,"isBracket":false,"isGlob":true,"isGlobstar":false,"isExtglob":false,"negated":false,"negatedExtglob":false}"#,
    );
}

#[test]
fn should_return_a_single_part_for_patterns_without_path_separators() {
    assert_eq!(parts(""), [""]);
    assert_eq!(parts("*"), ["*"]);
    assert_eq!(parts(".*"), [".*"]);
    assert_eq!(parts("**"), ["**"]);
    assert_eq!(parts("foo"), ["foo"]);
    assert_eq!(parts("!foo"), ["foo"]);
    assert_eq!(parts("foo*"), ["foo*"]);
    assert_eq!(parts("{1..9}"), ["{1..9}"]);
    assert_eq!(parts("c!(.)z"), ["c!(.)z"]);
    assert_eq!(parts("(b|a).(a)"), ["(b|a).(a)"]);
    assert_eq!(parts("+(a|b\\[)*"), ["+(a|b\\[)*"]);
    assert_eq!(parts("@(a|b).md"), ["@(a|b).md"]);
    assert_eq!(parts("(a/b)"), ["(a/b)"]);
    assert_eq!(parts("(a\\b)"), ["(a\\b)"]);
    assert_eq!(parts("foo\\[a\\/]"), ["foo\\[a\\/]"]);
    assert_eq!(parts("foo[/]bar"), ["foo[/]bar"]);
}

#[test]
fn should_preserve_leading_and_trailing_empty_parts() {
    assert_eq!(parts("/"), ["", ""]);
    assert_eq!(parts("/*"), ["", "*"]);
    assert_eq!(parts("/a"), ["", "a"]);
    assert_eq!(parts("/a/b"), ["", "a", "b"]);
    assert_eq!(parts("/a/b/"), ["", "a", "b", ""]);
    assert_eq!(parts("*/"), ["*", ""]);
    assert_eq!(parts("./"), [""]);
}

#[test]
fn should_split_only_on_unnested_and_unescaped_path_separators() {
    assert_eq!(
        parts("/dev\\/@(tcp|udp)\\/*\\/*"),
        ["", "dev\\/@(tcp|udp)\\/*\\/*"]
    );
    assert_eq!(parts("!(!(bar)/baz)"), ["!(!(bar)/baz)"]);
    assert_eq!(parts("(!(b/a))"), ["(!(b/a))"]);
    assert_eq!(parts("a/((b)/c)/d"), ["a", "((b)/c)", "d"]);
    assert_eq!(parts("a/(b\\)/c)/d"), ["a", "(b\\)/c)", "d"]);
    assert_eq!(parts("(a|b)/c"), ["(a|b)", "c"]);
    assert_eq!(
        parts("./directory/(a|b)/*.js"),
        ["directory", "(a|b)", "*.js"]
    );
    assert_eq!(parts("a/@(!(b)/c)/*.js"), ["a", "@(!(b)/c)", "*.js"]);
}

#[test]
fn should_return_parts_of_the_pattern() {
    assert_eq!(parts("./foo"), ["foo"]);
    assert_eq!(parts("../foo"), ["..", "foo"]);
    assert_eq!(parts("foo/bar"), ["foo", "bar"]);
    assert_eq!(parts("foo/*"), ["foo", "*"]);
    assert_eq!(parts("foo/**"), ["foo", "**"]);
    assert_eq!(parts("foo/**/*"), ["foo", "**", "*"]);
    assert_eq!(parts("フォルダ/**/*"), ["フォルダ", "**", "*"]);
    assert_eq!(parts("foo/!(abc)"), ["foo", "!(abc)"]);
    assert_eq!(parts("c/!(z)/v"), ["c", "!(z)", "v"]);
    assert_eq!(parts("c/@(z)/v"), ["c", "@(z)", "v"]);
    assert_eq!(parts("foo/(bar|baz)"), ["foo", "(bar|baz)"]);
    assert_eq!(parts("foo/(bar|baz)*"), ["foo", "(bar|baz)*"]);
    assert_eq!(parts("**/*(W*, *)*"), ["**", "*(W*, *)*"]);
    assert_eq!(parts("a/**@(/x|/z)/*.md"), ["a", "**@(/x|/z)", "*.md"]);
    assert_eq!(parts("foo/(bar|baz)/*.js"), ["foo", "(bar|baz)", "*.js"]);
    assert_eq!(
        parts("XXX/*/*/12/*/*/m/*/*"),
        ["XXX", "*", "*", "12", "*", "*", "m", "*", "*"]
    );
    assert_eq!(parts("foo/\\\"**\\\"/bar"), ["foo", "\\\"**\\\"", "bar"]);
    assert_eq!(parts("[0-9]/[0-9]"), ["[0-9]", "[0-9]"]);
    assert_eq!(parts("foo/[0-9]/[0-9]"), ["foo", "[0-9]", "[0-9]"]);
    assert_eq!(parts("foo[0-9]/bar[0-9]"), ["foo[0-9]", "bar[0-9]"]);
}

#[test]
fn should_get_a_base_name() {
    assert_eq!(base("js/*.js", "{}"), "js");
}

#[test]
fn should_get_a_base_name_from_a_nested_glob() {
    assert_eq!(base("js/**/test/*.js", "{}"), "js");
}

#[test]
fn should_get_a_base_name_from_a_flat_file() {
    assert_eq!(base("js/test/wow.js", "{}"), "js/test/wow.js");
}

#[test]
fn should_get_a_base_name_from_character_class_pattern() {
    assert_eq!(base("js/t[a-z]st}/*.js", "{}"), "js");
}

#[test]
fn should_get_a_base_name_from_extglob() {
    assert_eq!(base("js/t+(wo|est)/*.js", "{}"), "js");
}

#[test]
fn should_get_a_base_name_from_a_path_with_non_exglob_parens() {
    assert_eq!(base("(a|b)", "{}"), "");
    assert_eq!(base("foo/(a|b)", "{}"), "foo");
    assert_eq!(base("/(a|b)", "{}"), "/");
    assert_eq!(base("a/(b c)", "{}"), "a");
    assert_eq!(base("foo/(b c)/baz", "{}"), "foo");
    assert_eq!(base("a/(b c)/", "{}"), "a");
    assert_eq!(base("a/(b c)/d", "{}"), "a");
    assert_eq!(base("a/(b c)", r#"{"noparen":true}"#), "a/(b c)");
    assert_eq!(base("a/(b c)/", r#"{"noparen":true}"#), "a/(b c)/");
    assert_eq!(base("a/(b c)/d", r#"{"noparen":true}"#), "a/(b c)/d");
    assert_eq!(
        base("foo/(b c)/baz", r#"{"noparen":true}"#),
        "foo/(b c)/baz"
    );
    assert_eq!(
        base("path/(foo bar)/subdir/foo.*", r#"{"noparen":true}"#),
        "path/(foo bar)/subdir"
    );
    assert_eq!(base("a/\\(b c)", "{}"), "a/\\(b c)");
    assert_eq!(base("a/\\+\\(b c)/foo", "{}"), "a/\\+\\(b c)/foo");
    assert_eq!(base("js/t(wo|est)/*.js", "{}"), "js");
    assert_eq!(base("js/t/(wo|est)/*.js", "{}"), "js/t");
    assert_eq!(base("path/(foo bar)/subdir/foo.*", "{}"), "path");
    assert_eq!(base("path/(foo/bar|baz)", "{}"), "path");
    assert_eq!(base("path/(foo/bar|baz)/", "{}"), "path");
    assert_eq!(base("path/(to|from)", "{}"), "path");
    assert_eq!(base("path/\\(foo/bar|baz)/", "{}"), "path/\\(foo/bar|baz)/");
    assert_eq!(base("path/\\*(a|b)", "{}"), "path");
    assert_eq!(base("path/\\*(a|b)/subdir/foo.*", "{}"), "path");
    assert_eq!(base("path/\\*/(a|b)/subdir/foo.*", "{}"), "path/\\*");
    assert_eq!(
        base("path/\\*\\(a\\|b\\)/subdir/foo.*", "{}"),
        "path/\\*\\(a\\|b\\)/subdir"
    );
}

#[test]
fn should_support_simple_globs_with_backslash_path_separator() {
    assert_eq!(base("C:\\path\\*.js", "{}"), "C:\\path\\*.js");
    assert_eq!(base("C:\\\\path\\\\*.js", "{}"), "");
    assert_eq!(base("C:\\\\path\\*.js", "{}"), "C:\\\\path\\*.js");
}

#[test]
fn should_parse_globs() {
    assert_eq!(
        base_and_glob("!foo", "{}"),
        ("foo".to_string(), "".to_string())
    );
    assert_eq!(base_and_glob("*", "{}"), ("".to_string(), "*".to_string()));
    assert_eq!(
        base_and_glob("**", "{}"),
        ("".to_string(), "**".to_string())
    );
    assert_eq!(
        base_and_glob("**/*.md", "{}"),
        ("".to_string(), "**/*.md".to_string())
    );
    assert_eq!(
        base_and_glob("**/*.min.js", "{}"),
        ("".to_string(), "**/*.min.js".to_string())
    );
    assert_eq!(
        base_and_glob("**/*foo.js", "{}"),
        ("".to_string(), "**/*foo.js".to_string())
    );
    assert_eq!(
        base_and_glob("**/.*", "{}"),
        ("".to_string(), "**/.*".to_string())
    );
    assert_eq!(
        base_and_glob("**/d", "{}"),
        ("".to_string(), "**/d".to_string())
    );
    assert_eq!(
        base_and_glob("*.*", "{}"),
        ("".to_string(), "*.*".to_string())
    );
    assert_eq!(
        base_and_glob("*.js", "{}"),
        ("".to_string(), "*.js".to_string())
    );
    assert_eq!(
        base_and_glob("*.md", "{}"),
        ("".to_string(), "*.md".to_string())
    );
    assert_eq!(
        base_and_glob("*.min.js", "{}"),
        ("".to_string(), "*.min.js".to_string())
    );
    assert_eq!(
        base_and_glob("*/*", "{}"),
        ("".to_string(), "*/*".to_string())
    );
    assert_eq!(
        base_and_glob("*/*/*/*", "{}"),
        ("".to_string(), "*/*/*/*".to_string())
    );
    assert_eq!(
        base_and_glob("*/*/*/e", "{}"),
        ("".to_string(), "*/*/*/e".to_string())
    );
    assert_eq!(
        base_and_glob("*/b/*/e", "{}"),
        ("".to_string(), "*/b/*/e".to_string())
    );
    assert_eq!(
        base_and_glob("*b", "{}"),
        ("".to_string(), "*b".to_string())
    );
    assert_eq!(
        base_and_glob(".*", "{}"),
        ("".to_string(), ".*".to_string())
    );
    assert_eq!(base_and_glob("*", "{}"), ("".to_string(), "*".to_string()));
    assert_eq!(
        base_and_glob("a/**/j/**/z/*.md", "{}"),
        ("a".to_string(), "**/j/**/z/*.md".to_string())
    );
    assert_eq!(
        base_and_glob("a/**/z/*.md", "{}"),
        ("a".to_string(), "**/z/*.md".to_string())
    );
    assert_eq!(
        base_and_glob("node_modules/*-glob/**/*.js", "{}"),
        ("node_modules".to_string(), "*-glob/**/*.js".to_string())
    );
    assert_eq!(
        base_and_glob("{a/b/{c,/foo.js}/e.f.g}", "{}"),
        ("".to_string(), "{a/b/{c,/foo.js}/e.f.g}".to_string())
    );
    assert_eq!(
        base_and_glob(".a*", "{}"),
        ("".to_string(), ".a*".to_string())
    );
    assert_eq!(
        base_and_glob(".b*", "{}"),
        ("".to_string(), ".b*".to_string())
    );
    assert_eq!(
        base_and_glob("/*", "{}"),
        ("/".to_string(), "*".to_string())
    );
    assert_eq!(
        base_and_glob("a/***", "{}"),
        ("a".to_string(), "***".to_string())
    );
    assert_eq!(
        base_and_glob("a/**/b/*.{foo,bar}", "{}"),
        ("a".to_string(), "**/b/*.{foo,bar}".to_string())
    );
    assert_eq!(
        base_and_glob("a/**/c/*", "{}"),
        ("a".to_string(), "**/c/*".to_string())
    );
    assert_eq!(
        base_and_glob("a/**/c/*.md", "{}"),
        ("a".to_string(), "**/c/*.md".to_string())
    );
    assert_eq!(
        base_and_glob("a/**/e", "{}"),
        ("a".to_string(), "**/e".to_string())
    );
    assert_eq!(
        base_and_glob("a/**/j/**/z/*.md", "{}"),
        ("a".to_string(), "**/j/**/z/*.md".to_string())
    );
    assert_eq!(
        base_and_glob("a/**/z/*.md", "{}"),
        ("a".to_string(), "**/z/*.md".to_string())
    );
    assert_eq!(
        base_and_glob("a/**c*", "{}"),
        ("a".to_string(), "**c*".to_string())
    );
    assert_eq!(
        base_and_glob("a/**c/*", "{}"),
        ("a".to_string(), "**c/*".to_string())
    );
    assert_eq!(
        base_and_glob("a/*/*/e", "{}"),
        ("a".to_string(), "*/*/e".to_string())
    );
    assert_eq!(
        base_and_glob("a/*/c/*.md", "{}"),
        ("a".to_string(), "*/c/*.md".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/**/c{d,e}/**/xyz.md", "{}"),
        ("a/b".to_string(), "**/c{d,e}/**/xyz.md".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/**/e", "{}"),
        ("a/b".to_string(), "**/e".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/*.{foo,bar}", "{}"),
        ("a/b".to_string(), "*.{foo,bar}".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/*/e", "{}"),
        ("a/b".to_string(), "*/e".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/.git/", "{}"),
        ("a/b/.git/".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/.git/**", "{}"),
        ("a/b/.git".to_string(), "**".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/.{foo,bar}", "{}"),
        ("a/b".to_string(), ".{foo,bar}".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/c/*", "{}"),
        ("a/b/c".to_string(), "*".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/c/**/*.min.js", "{}"),
        ("a/b/c".to_string(), "**/*.min.js".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/c/*.md", "{}"),
        ("a/b/c".to_string(), "*.md".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/c/.*.md", "{}"),
        ("a/b/c".to_string(), ".*.md".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/{c,.gitignore,{a,b}}/{a,b}/abc.foo.js", "{}"),
        (
            "a/b".to_string(),
            "{c,.gitignore,{a,b}}/{a,b}/abc.foo.js".to_string()
        )
    );
    assert_eq!(
        base_and_glob("a/b/{c,/.gitignore}", "{}"),
        ("a/b".to_string(), "{c,/.gitignore}".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/{c,d}/", "{}"),
        ("a/b".to_string(), "{c,d}/".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/{c,d}/e/f.g", "{}"),
        ("a/b".to_string(), "{c,d}/e/f.g".to_string())
    );
    assert_eq!(
        base_and_glob("b/*/*/*", "{}"),
        ("b".to_string(), "*/*/*".to_string())
    );
}

#[test]
fn should_support_file_extensions() {
    assert_eq!(
        base_and_glob(".md", "{}"),
        (".md".to_string(), "".to_string())
    );
}

#[test]
fn should_support_negation_pattern() {
    assert_eq!(
        base_and_glob("!*.min.js", "{}"),
        ("".to_string(), "*.min.js".to_string())
    );
    assert_eq!(
        base_and_glob("!foo", "{}"),
        ("foo".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("!foo/*.js", "{}"),
        ("foo".to_string(), "*.js".to_string())
    );
    assert_eq!(
        base_and_glob("!foo/(a|b).min.js", "{}"),
        ("foo".to_string(), "(a|b).min.js".to_string())
    );
    assert_eq!(
        base_and_glob("!foo/[a-b].min.js", "{}"),
        ("foo".to_string(), "[a-b].min.js".to_string())
    );
    assert_eq!(
        base_and_glob("!foo/{a,b}.min.js", "{}"),
        ("foo".to_string(), "{a,b}.min.js".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/c/!foo", "{}"),
        ("a/b/c/!foo".to_string(), "".to_string())
    );
}

#[test]
fn should_support_extglobs() {
    assert_eq!(
        base_and_glob("/a/b/!(a|b)/e.f.g/", "{}"),
        ("/a/b".to_string(), "!(a|b)/e.f.g/".to_string())
    );
    assert_eq!(
        base_and_glob("/a/b/@(a|b)/e.f.g/", "{}"),
        ("/a/b".to_string(), "@(a|b)/e.f.g/".to_string())
    );
    assert_eq!(
        base_and_glob("@(a|b)/e.f.g/", "{}"),
        ("".to_string(), "@(a|b)/e.f.g/".to_string())
    );
    assert_eq!(base("path/!(to|from)", "{}"), "path");
    assert_eq!(base("path/*(to|from)", "{}"), "path");
    assert_eq!(base("path/+(to|from)", "{}"), "path");
    assert_eq!(base("path/?(to|from)", "{}"), "path");
    assert_eq!(base("path/@(to|from)", "{}"), "path");
}

#[test]
fn should_support_regex_character_classes() {
    assert_eq!(
        base_and_glob("[a-c]b*", "{}"),
        ("".to_string(), "[a-c]b*".to_string())
    );
    assert_eq!(
        base_and_glob("[a-j]*[^c]", "{}"),
        ("".to_string(), "[a-j]*[^c]".to_string())
    );
    assert_eq!(
        base_and_glob("[a-j]*[^c]b/c", "{}"),
        ("".to_string(), "[a-j]*[^c]b/c".to_string())
    );
    assert_eq!(
        base_and_glob("[a-j]*[^c]bc", "{}"),
        ("".to_string(), "[a-j]*[^c]bc".to_string())
    );
    assert_eq!(
        base_and_glob("[ab][ab]", "{}"),
        ("".to_string(), "[ab][ab]".to_string())
    );
    assert_eq!(
        base_and_glob("foo/[a-b].min.js", "{}"),
        ("foo".to_string(), "[a-b].min.js".to_string())
    );
    assert_eq!(base("path/foo[a\\/]/", r#"{"unescape":true}"#), "path");
    assert_eq!(
        base("path/foo\\[a\\/]/", r#"{"unescape":true}"#),
        "path/foo[a\\/]/"
    );
    assert_eq!(base("foo[a\\/]", r#"{"unescape":true}"#), "");
    assert_eq!(base("foo\\[a\\/]", r#"{"unescape":true}"#), "foo[a\\/]");
}

#[test]
fn should_support_qmarks() {
    assert_eq!(base_and_glob("?", "{}"), ("".to_string(), "?".to_string()));
    assert_eq!(
        base_and_glob("?/?", "{}"),
        ("".to_string(), "?/?".to_string())
    );
    assert_eq!(
        base_and_glob("??", "{}"),
        ("".to_string(), "??".to_string())
    );
    assert_eq!(
        base_and_glob("???", "{}"),
        ("".to_string(), "???".to_string())
    );
    assert_eq!(
        base_and_glob("?a", "{}"),
        ("".to_string(), "?a".to_string())
    );
    assert_eq!(
        base_and_glob("?b", "{}"),
        ("".to_string(), "?b".to_string())
    );
    assert_eq!(
        base_and_glob("a?b", "{}"),
        ("".to_string(), "a?b".to_string())
    );
    assert_eq!(
        base_and_glob("a/?/c.js", "{}"),
        ("a".to_string(), "?/c.js".to_string())
    );
    assert_eq!(
        base_and_glob("a/?/c.md", "{}"),
        ("a".to_string(), "?/c.md".to_string())
    );
    assert_eq!(
        base_and_glob("a/?/c/?/*/f.js", "{}"),
        ("a".to_string(), "?/c/?/*/f.js".to_string())
    );
    assert_eq!(
        base_and_glob("a/?/c/?/*/f.md", "{}"),
        ("a".to_string(), "?/c/?/*/f.md".to_string())
    );
    assert_eq!(
        base_and_glob("a/?/c/?/e.js", "{}"),
        ("a".to_string(), "?/c/?/e.js".to_string())
    );
    assert_eq!(
        base_and_glob("a/?/c/?/e.md", "{}"),
        ("a".to_string(), "?/c/?/e.md".to_string())
    );
    assert_eq!(
        base_and_glob("a/?/c/???/e.js", "{}"),
        ("a".to_string(), "?/c/???/e.js".to_string())
    );
    assert_eq!(
        base_and_glob("a/?/c/???/e.md", "{}"),
        ("a".to_string(), "?/c/???/e.md".to_string())
    );
    assert_eq!(
        base_and_glob("a/??/c.js", "{}"),
        ("a".to_string(), "??/c.js".to_string())
    );
    assert_eq!(
        base_and_glob("a/??/c.md", "{}"),
        ("a".to_string(), "??/c.md".to_string())
    );
    assert_eq!(
        base_and_glob("a/???/c.js", "{}"),
        ("a".to_string(), "???/c.js".to_string())
    );
    assert_eq!(
        base_and_glob("a/???/c.md", "{}"),
        ("a".to_string(), "???/c.md".to_string())
    );
    assert_eq!(
        base_and_glob("a/????/c.js", "{}"),
        ("a".to_string(), "????/c.js".to_string())
    );
}

#[test]
fn should_support_non_glob_patterns() {
    assert_eq!(base_and_glob("", "{}"), ("".to_string(), "".to_string()));
    assert_eq!(base_and_glob(".", "{}"), (".".to_string(), "".to_string()));
    assert_eq!(base_and_glob("a", "{}"), ("a".to_string(), "".to_string()));
    assert_eq!(
        base_and_glob(".a", "{}"),
        (".a".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("/a", "{}"),
        ("/a".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("a/", "{}"),
        ("a/".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("/a/", "{}"),
        ("/a/".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("/a/b/c", "{}"),
        ("/a/b/c".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("/a/b/c/", "{}"),
        ("/a/b/c/".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/c/", "{}"),
        ("a/b/c/".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("a.min.js", "{}"),
        ("a.min.js".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("a/.x.md", "{}"),
        ("a/.x.md".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/.gitignore", "{}"),
        ("a/b/.gitignore".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/c/d.md", "{}"),
        ("a/b/c/d.md".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/c/d.e.f/g.min.js", "{}"),
        ("a/b/c/d.e.f/g.min.js".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/.git", "{}"),
        ("a/b/.git".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/.git/", "{}"),
        ("a/b/.git/".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/c", "{}"),
        ("a/b/c".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/c.d/e.md", "{}"),
        ("a/b/c.d/e.md".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/c.md", "{}"),
        ("a/b/c.md".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/c.min.js", "{}"),
        ("a/b/c.min.js".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/git/", "{}"),
        ("a/b/git/".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("aa", "{}"),
        ("aa".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("ab", "{}"),
        ("ab".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("bb", "{}"),
        ("bb".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("c.md", "{}"),
        ("c.md".to_string(), "".to_string())
    );
    assert_eq!(
        base_and_glob("foo", "{}"),
        ("foo".to_string(), "".to_string())
    );
}

#[test]
fn should_recognize_brace_sets() {
    assert_eq!(base("path/{to,from}", "{}"), "path");
    assert_eq!(base("path/{foo,bar}/", "{}"), "path");
    assert_eq!(base("js/{src,test}/*.js", "{}"), "js");
    assert_eq!(base("{a,b}", "{}"), "");
    assert_eq!(base("/{a,b}", "{}"), "/");
    assert_eq!(base("/{a,b}/", "{}"), "/");
}

#[test]
fn should_recognize_brace_ranges() {
    assert_eq!(base("js/test{0..9}/*.js", "{}"), "js");
}

#[test]
fn should_respect_brace_enclosures_with_embedded_separators() {
    assert_eq!(
        base("path/{,/,bar/baz,qux}/", r#"{"unescape":true}"#),
        "path"
    );
    assert_eq!(
        base("path/\\{,/,bar/baz,qux}/", r#"{"unescape":true}"#),
        "path/{,/,bar/baz,qux}/"
    );
    assert_eq!(
        base("path/\\{,/,bar/baz,qux\\}/", r#"{"unescape":true}"#),
        "path/{,/,bar/baz,qux}/"
    );
    assert_eq!(base("/{,/,bar/baz,qux}/", r#"{"unescape":true}"#), "/");
    assert_eq!(
        base("/\\{,/,bar/baz,qux}/", r#"{"unescape":true}"#),
        "/{,/,bar/baz,qux}/"
    );
    assert_eq!(base("{,/,bar/baz,qux}", r#"{"unescape":true}"#), "");
    assert_eq!(
        base("\\{,/,bar/baz,qux\\}", r#"{"unescape":true}"#),
        "{,/,bar/baz,qux}"
    );
    assert_eq!(
        base("\\{,/,bar/baz,qux}/", r#"{"unescape":true}"#),
        "{,/,bar/baz,qux}/"
    );
}

#[test]
fn should_handle_escaped_nested_braces() {
    assert_eq!(
        base("\\{../,./,\\{bar,/baz},qux}", r#"{"unescape":true}"#),
        "{../,./,{bar,/baz},qux}"
    );
    assert_eq!(
        base("\\{../,./,\\{bar,/baz},qux}/", r#"{"unescape":true}"#),
        "{../,./,{bar,/baz},qux}/"
    );
    assert_eq!(
        base("path/\\{,/,bar/{baz,qux}}/", r#"{"unescape":true}"#),
        "path/{,/,bar/{baz,qux}}/"
    );
    assert_eq!(
        base("path/\\{../,./,\\{bar,/baz},qux}/", r#"{"unescape":true}"#),
        "path/{../,./,{bar,/baz},qux}/"
    );
    assert_eq!(
        base("path/\\{../,./,\\{bar,/baz},qux}/", r#"{"unescape":true}"#),
        "path/{../,./,{bar,/baz},qux}/"
    );
    assert_eq!(
        base("path/\\{../,./,{bar,/baz},qux}/", r#"{"unescape":true}"#),
        "path/{../,./,{bar,/baz},qux}/"
    );
    assert_eq!(
        base("path/{,/,bar/\\{baz,qux}}/", r#"{"unescape":true}"#),
        "path"
    );
}

#[test]
fn should_recognize_escaped_braces() {
    assert_eq!(base("\\{foo,bar\\}", r#"{"unescape":true}"#), "{foo,bar}");
    assert_eq!(base("\\{foo,bar\\}/", r#"{"unescape":true}"#), "{foo,bar}/");
    assert_eq!(base("\\{foo,bar}/", r#"{"unescape":true}"#), "{foo,bar}/");
    assert_eq!(
        base("path/\\{foo,bar}/", r#"{"unescape":true}"#),
        "path/{foo,bar}/"
    );
}

#[test]
fn should_get_a_base_name_from_a_complex_brace_glob() {
    assert_eq!(base("one/{foo,bar}/**/{baz,qux}/*.txt", "{}"), "one");
    assert_eq!(base("two/baz/**/{abc,xyz}/*.js", "{}"), "two/baz");
    assert_eq!(base("foo/{bar,baz}/**/aaa/{bbb,ccc}", "{}"), "foo");
}

#[test]
fn should_support_braces_no_path() {
    assert_eq!(
        base_and_glob("/a/b/{c,/foo.js}/e.f.g/", "{}"),
        ("/a/b".to_string(), "{c,/foo.js}/e.f.g/".to_string())
    );
    assert_eq!(
        base_and_glob("{a/b/c.js,/a/b/{c,/foo.js}/e.f.g/}", "{}"),
        (
            "".to_string(),
            "{a/b/c.js,/a/b/{c,/foo.js}/e.f.g/}".to_string()
        )
    );
    assert_eq!(
        base_and_glob("/a/b/{c,d}/", "{}"),
        ("/a/b".to_string(), "{c,d}/".to_string())
    );
    assert_eq!(
        base_and_glob("/a/b/{c,d}/*.js", "{}"),
        ("/a/b".to_string(), "{c,d}/*.js".to_string())
    );
    assert_eq!(
        base_and_glob("/a/b/{c,d}/*.min.js", "{}"),
        ("/a/b".to_string(), "{c,d}/*.min.js".to_string())
    );
    assert_eq!(
        base_and_glob("/a/b/{c,d}/e.f.g/", "{}"),
        ("/a/b".to_string(), "{c,d}/e.f.g/".to_string())
    );
    assert_eq!(
        base_and_glob("{.,*}", "{}"),
        ("".to_string(), "{.,*}".to_string())
    );
}

#[test]
fn should_support_braces_in_filename() {
    assert_eq!(
        base_and_glob("a/b/.{c,.gitignore}", "{}"),
        ("a/b".to_string(), ".{c,.gitignore}".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/.{c,/.gitignore}", "{}"),
        ("a/b".to_string(), ".{c,/.gitignore}".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/.{foo,bar}", "{}"),
        ("a/b".to_string(), ".{foo,bar}".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/{c,.gitignore}", "{}"),
        ("a/b".to_string(), "{c,.gitignore}".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/{c,/.gitignore}", "{}"),
        ("a/b".to_string(), "{c,/.gitignore}".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/{c,/gitignore}", "{}"),
        ("a/b".to_string(), "{c,/gitignore}".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/{c,d}", "{}"),
        ("a/b".to_string(), "{c,d}".to_string())
    );
}

#[test]
fn should_support_braces_in_dirname() {
    assert_eq!(
        base_and_glob("a/b/{c,./d}/e/f.g", "{}"),
        ("a/b".to_string(), "{c,./d}/e/f.g".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/{c,./d}/e/f.min.g", "{}"),
        ("a/b".to_string(), "{c,./d}/e/f.min.g".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/{c,.gitignore,{a,./b}}/{a,b}/abc.foo.js", "{}"),
        (
            "a/b".to_string(),
            "{c,.gitignore,{a,./b}}/{a,b}/abc.foo.js".to_string()
        )
    );
    assert_eq!(
        base_and_glob("a/b/{c,.gitignore,{a,b}}/{a,b}/*.foo.js", "{}"),
        (
            "a/b".to_string(),
            "{c,.gitignore,{a,b}}/{a,b}/*.foo.js".to_string()
        )
    );
    assert_eq!(
        base_and_glob("a/b/{c,.gitignore,{a,b}}/{a,b}/abc.foo.js", "{}"),
        (
            "a/b".to_string(),
            "{c,.gitignore,{a,b}}/{a,b}/abc.foo.js".to_string()
        )
    );
    assert_eq!(
        base_and_glob("a/b/{c,/d}/e/f.g", "{}"),
        ("a/b".to_string(), "{c,/d}/e/f.g".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/{c,/d}/e/f.min.g", "{}"),
        ("a/b".to_string(), "{c,/d}/e/f.min.g".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/{c,d}/", "{}"),
        ("a/b".to_string(), "{c,d}/".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/{c,d}/*.js", "{}"),
        ("a/b".to_string(), "{c,d}/*.js".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/{c,d}/*.min.js", "{}"),
        ("a/b".to_string(), "{c,d}/*.min.js".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/{c,d}/e.f.g/", "{}"),
        ("a/b".to_string(), "{c,d}/e.f.g/".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/{c,d}/e/f.g", "{}"),
        ("a/b".to_string(), "{c,d}/e/f.g".to_string())
    );
    assert_eq!(
        base_and_glob("a/b/{c,d}/e/f.min.g", "{}"),
        ("a/b".to_string(), "{c,d}/e/f.min.g".to_string())
    );
    assert_eq!(
        base_and_glob("foo/{a,b}.min.js", "{}"),
        ("foo".to_string(), "{a,b}.min.js".to_string())
    );
}
