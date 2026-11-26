// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/bash.spec.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn a_b_x_should_match_x() {
    assert!(is_match_with("a/b/.x", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn x_should_match_x() {
    assert!(is_match_with(".x", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn x_should_match_x_2() {
    assert!(is_match_with(".x/", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn x_a_should_match_x() {
    assert!(is_match_with(".x/a", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn x_a_b_should_match_x() {
    assert!(is_match_with(".x/a/b", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn x_x_should_match_x() {
    assert!(is_match_with(".x/.x", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn a_x_should_match_x() {
    assert!(is_match_with("a/.x", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn a_b_x_c_should_match_x() {
    assert!(is_match_with("a/b/.x/c", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn a_b_x_c_d_should_match_x() {
    assert!(is_match_with("a/b/.x/c/d", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn a_b_x_c_d_e_should_match_x() {
    assert!(is_match_with(
        "a/b/.x/c/d/e",
        "**/.x/**",
        r#"{"bash":true}"#
    ));
}

#[test]
fn a_b_x_should_match_x_2() {
    assert!(is_match_with("a/b/.x/", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn a_x_b_should_match_x() {
    assert!(is_match_with("a/.x/b", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn a_x_b_x_c_should_not_match_x() {
    assert!(!is_match_with(
        "a/.x/b/.x/c",
        "**/.x/**",
        r#"{"bash":true}"#
    ));
}

#[test]
fn bashrc_should_not_match_bashrc() {
    assert!(!is_match_with(".bashrc", "?bashrc", r#"{"bash":true}"#));
}

#[test]
fn should_match_trailing_slashes_with_stars() {
    assert!(is_match_with(".bar.baz/", ".*.*", r#"{"bash":true}"#));
}

#[test]
fn bar_baz_should_match() {
    assert!(is_match_with(".bar.baz/", ".*.*/", r#"{"bash":true}"#));
}

#[test]
fn bar_baz_should_match_2() {
    assert!(is_match_with(".bar.baz", ".*.*", r#"{"bash":true}"#));
}

#[test]
fn a_b_x_should_match_x_3() {
    assert!(is_match_with("a/b/.x", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn x_should_match_x_3() {
    assert!(is_match_with(".x", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn x_should_match_x_4() {
    assert!(is_match_with(".x/", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn x_a_should_match_x_2() {
    assert!(is_match_with(".x/a", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn x_a_b_should_match_x_2() {
    assert!(is_match_with(".x/a/b", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn x_x_should_match_x_2() {
    assert!(is_match_with(".x/.x", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn a_x_should_match_x_2() {
    assert!(is_match_with("a/.x", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn a_b_x_c_should_match_x_2() {
    assert!(is_match_with("a/b/.x/c", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn a_b_x_c_d_should_match_x_2() {
    assert!(is_match_with("a/b/.x/c/d", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn a_b_x_c_d_e_should_match_x_2() {
    assert!(is_match_with(
        "a/b/.x/c/d/e",
        "**/.x/**",
        r#"{"bash":true}"#
    ));
}

#[test]
fn a_b_x_should_match_x_4() {
    assert!(is_match_with("a/b/.x/", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn a_x_b_should_match_x_2() {
    assert!(is_match_with("a/.x/b", "**/.x/**", r#"{"bash":true}"#));
}

#[test]
fn a_x_b_x_c_should_not_match_x_2() {
    assert!(!is_match_with(
        "a/.x/b/.x/c",
        "**/.x/**",
        r#"{"bash":true}"#
    ));
}

#[test]
fn a_c_b_should_match_a_b() {
    assert!(is_match_with("a/c/b", "a/*/b", r#"{"bash":true}"#));
}

#[test]
fn a_d_b_should_not_match_a_b() {
    assert!(!is_match_with("a/.d/b", "a/*/b", r#"{"bash":true}"#));
}

#[test]
fn a_b_should_not_match_a_b() {
    assert!(!is_match_with("a/./b", "a/*/b", r#"{"bash":true}"#));
}

#[test]
fn a_b_should_not_match_a_b_2() {
    assert!(!is_match_with("a/../b", "a/*/b", r#"{"bash":true}"#));
}

#[test]
fn ab_should_match_ab() {
    assert!(is_match_with("ab", "ab**", r#"{"bash":true}"#));
}

#[test]
fn abcdef_should_match_ab() {
    assert!(is_match_with("abcdef", "ab**", r#"{"bash":true}"#));
}

#[test]
fn abef_should_match_ab() {
    assert!(is_match_with("abef", "ab**", r#"{"bash":true}"#));
}

#[test]
fn abcfef_should_match_ab() {
    assert!(is_match_with("abcfef", "ab**", r#"{"bash":true}"#));
}

#[test]
fn ab_should_not_match_ab_ef() {
    assert!(!is_match_with("ab", "ab***ef", r#"{"bash":true}"#));
}

#[test]
fn abcdef_should_match_ab_ef() {
    assert!(is_match_with("abcdef", "ab***ef", r#"{"bash":true}"#));
}

#[test]
fn abef_should_match_ab_ef() {
    assert!(is_match_with("abef", "ab***ef", r#"{"bash":true}"#));
}

#[test]
fn abcfef_should_match_ab_ef() {
    assert!(is_match_with("abcfef", "ab***ef", r#"{"bash":true}"#));
}

#[test]
fn bashrc_should_not_match_bashrc_2() {
    assert!(!is_match_with(".bashrc", "?bashrc", r#"{"bash":true}"#));
}

#[test]
fn abbc_should_not_match_ab_bc() {
    assert!(!is_match_with("abbc", "ab?bc", r#"{"bash":true}"#));
}

#[test]
fn abc_should_not_match_ab_bc() {
    assert!(!is_match_with("abc", "ab?bc", r#"{"bash":true}"#));
}

#[test]
fn a_a_should_match_a_d_a_b() {
    assert!(is_match_with("a.a", "[a-d]*.[a-b]", r#"{"bash":true}"#));
}

#[test]
fn a_b_should_match_a_d_a_b() {
    assert!(is_match_with("a.b", "[a-d]*.[a-b]", r#"{"bash":true}"#));
}

#[test]
fn c_a_should_match_a_d_a_b() {
    assert!(is_match_with("c.a", "[a-d]*.[a-b]", r#"{"bash":true}"#));
}

#[test]
fn a_a_a_should_match_a_d_a_b() {
    assert!(is_match_with("a.a.a", "[a-d]*.[a-b]", r#"{"bash":true}"#));
}

#[test]
fn a_a_a_should_match_a_d_a_b_a_b() {
    assert!(is_match_with(
        "a.a.a",
        "[a-d]*.[a-b]*.[a-b]",
        r#"{"bash":true}"#
    ));
}

#[test]
fn a_a_should_match_a_b() {
    assert!(is_match_with("a.a", "*.[a-b]", r#"{"bash":true}"#));
}

#[test]
fn a_b_should_match_a_b() {
    assert!(is_match_with("a.b", "*.[a-b]", r#"{"bash":true}"#));
}

#[test]
fn a_a_a_should_match_a_b() {
    assert!(is_match_with("a.a.a", "*.[a-b]", r#"{"bash":true}"#));
}

#[test]
fn c_a_should_match_a_b() {
    assert!(is_match_with("c.a", "*.[a-b]", r#"{"bash":true}"#));
}

#[test]
fn d_a_d_should_not_match_a_b() {
    assert!(!is_match_with("d.a.d", "*.[a-b]", r#"{"bash":true}"#));
}

#[test]
fn a_bb_should_not_match_a_b() {
    assert!(!is_match_with("a.bb", "*.[a-b]", r#"{"bash":true}"#));
}

#[test]
fn a_ccc_should_not_match_a_b() {
    assert!(!is_match_with("a.ccc", "*.[a-b]", r#"{"bash":true}"#));
}

#[test]
fn c_ccc_should_not_match_a_b() {
    assert!(!is_match_with("c.ccc", "*.[a-b]", r#"{"bash":true}"#));
}

#[test]
fn a_a_should_match_a_b_2() {
    assert!(is_match_with("a.a", "*.[a-b]*", r#"{"bash":true}"#));
}

#[test]
fn a_b_should_match_a_b_2() {
    assert!(is_match_with("a.b", "*.[a-b]*", r#"{"bash":true}"#));
}

#[test]
fn a_a_a_should_match_a_b_2() {
    assert!(is_match_with("a.a.a", "*.[a-b]*", r#"{"bash":true}"#));
}

#[test]
fn c_a_should_match_a_b_2() {
    assert!(is_match_with("c.a", "*.[a-b]*", r#"{"bash":true}"#));
}

#[test]
fn d_a_d_should_match_a_b() {
    assert!(is_match_with("d.a.d", "*.[a-b]*", r#"{"bash":true}"#));
}

#[test]
fn d_a_d_should_not_match_a_b_a_b() {
    assert!(!is_match_with(
        "d.a.d",
        "*.[a-b]*.[a-b]*",
        r#"{"bash":true}"#
    ));
}

#[test]
fn d_a_d_should_match_a_d_a_d() {
    assert!(is_match_with(
        "d.a.d",
        "*.[a-d]*.[a-d]*",
        r#"{"bash":true}"#
    ));
}

#[test]
fn a_bb_should_match_a_b() {
    assert!(is_match_with("a.bb", "*.[a-b]*", r#"{"bash":true}"#));
}

#[test]
fn a_ccc_should_not_match_a_b_2() {
    assert!(!is_match_with("a.ccc", "*.[a-b]*", r#"{"bash":true}"#));
}

#[test]
fn c_ccc_should_not_match_a_b_2() {
    assert!(!is_match_with("c.ccc", "*.[a-b]*", r#"{"bash":true}"#));
}

#[test]
fn a_a_should_match_a_b_a_b() {
    assert!(is_match_with("a.a", "*[a-b].[a-b]*", r#"{"bash":true}"#));
}

#[test]
fn a_b_should_match_a_b_a_b() {
    assert!(is_match_with("a.b", "*[a-b].[a-b]*", r#"{"bash":true}"#));
}

#[test]
fn a_a_a_should_match_a_b_a_b() {
    assert!(is_match_with("a.a.a", "*[a-b].[a-b]*", r#"{"bash":true}"#));
}

#[test]
fn c_a_should_not_match_a_b_a_b() {
    assert!(!is_match_with("c.a", "*[a-b].[a-b]*", r#"{"bash":true}"#));
}

#[test]
fn d_a_d_should_not_match_a_b_a_b_2() {
    assert!(!is_match_with("d.a.d", "*[a-b].[a-b]*", r#"{"bash":true}"#));
}

#[test]
fn a_bb_should_match_a_b_a_b() {
    assert!(is_match_with("a.bb", "*[a-b].[a-b]*", r#"{"bash":true}"#));
}

#[test]
fn a_ccc_should_not_match_a_b_a_b() {
    assert!(!is_match_with("a.ccc", "*[a-b].[a-b]*", r#"{"bash":true}"#));
}

#[test]
fn c_ccc_should_not_match_a_b_a_b() {
    assert!(!is_match_with("c.ccc", "*[a-b].[a-b]*", r#"{"bash":true}"#));
}

#[test]
fn abd_should_match_a_y_c() {
    assert!(is_match_with("abd", "[a-y]*[^c]", r#"{"bash":true}"#));
}

#[test]
fn abe_should_match_a_y_c() {
    assert!(is_match_with("abe", "[a-y]*[^c]", r#"{"bash":true}"#));
}

#[test]
fn bb_should_match_a_y_c() {
    assert!(is_match_with("bb", "[a-y]*[^c]", r#"{"bash":true}"#));
}

#[test]
fn bcd_should_match_a_y_c() {
    assert!(is_match_with("bcd", "[a-y]*[^c]", r#"{"bash":true}"#));
}

#[test]
fn ca_should_match_a_y_c() {
    assert!(is_match_with("ca", "[a-y]*[^c]", r#"{"bash":true}"#));
}

#[test]
fn cb_should_match_a_y_c() {
    assert!(is_match_with("cb", "[a-y]*[^c]", r#"{"bash":true}"#));
}

#[test]
fn dd_should_match_a_y_c() {
    assert!(is_match_with("dd", "[a-y]*[^c]", r#"{"bash":true}"#));
}

#[test]
fn de_should_match_a_y_c() {
    assert!(is_match_with("de", "[a-y]*[^c]", r#"{"bash":true}"#));
}

#[test]
fn bdir_should_match_a_y_c() {
    assert!(is_match_with("bdir/", "[a-y]*[^c]", r#"{"bash":true}"#));
}

#[test]
fn abd_should_match() {
    assert!(is_match_with("abd", "**/*", r#"{"bash":true}"#));
}

#[test]
fn a_js_should_match_js() {
    assert!(is_match_with("a.js", "**/*.js", r#"{"bash":true}"#));
}

#[test]
fn a_a_js_should_match_js() {
    assert!(is_match_with("a/a.js", "**/*.js", r#"{"bash":true}"#));
}

#[test]
fn a_a_b_js_should_match_js() {
    assert!(is_match_with("a/a/b.js", "**/*.js", r#"{"bash":true}"#));
}

#[test]
fn a_b_z_js_should_match_a_b_js() {
    assert!(is_match_with("a/b/z.js", "a/b/**/*.js", r#"{"bash":true}"#));
}

#[test]
fn a_b_c_z_js_should_match_a_b_js() {
    assert!(is_match_with(
        "a/b/c/z.js",
        "a/b/**/*.js",
        r#"{"bash":true}"#
    ));
}

#[test]
fn foo_md_should_match_md() {
    assert!(is_match_with("foo.md", "**/*.md", r#"{"bash":true}"#));
}

#[test]
fn foo_bar_md_should_match_md() {
    assert!(is_match_with("foo/bar.md", "**/*.md", r#"{"bash":true}"#));
}

#[test]
fn foo_bar_should_match_foo_bar() {
    assert!(is_match_with("foo/bar", "foo/**/bar", r#"{"bash":true}"#));
}

#[test]
fn foo_bar_should_match_foo_bar_2() {
    assert!(is_match_with("foo/bar", "foo/**bar", r#"{"bash":true}"#));
}

#[test]
fn ab_a_d_should_match() {
    assert!(is_match_with("ab/a/d", "**/*", r#"{"bash":true}"#));
}

#[test]
fn ab_b_should_match() {
    assert!(is_match_with("ab/b", "**/*", r#"{"bash":true}"#));
}

#[test]
fn a_b_c_d_a_js_should_match() {
    assert!(is_match_with("a/b/c/d/a.js", "**/*", r#"{"bash":true}"#));
}

#[test]
fn a_b_c_js_should_match() {
    assert!(is_match_with("a/b/c.js", "**/*", r#"{"bash":true}"#));
}

#[test]
fn a_b_c_txt_should_match() {
    assert!(is_match_with("a/b/c.txt", "**/*", r#"{"bash":true}"#));
}

#[test]
fn a_b_js_c_txt_should_match() {
    assert!(is_match_with("a/b/.js/c.txt", "**/*", r#"{"bash":true}"#));
}

#[test]
fn a_js_should_match() {
    assert!(is_match_with("a.js", "**/*", r#"{"bash":true}"#));
}

#[test]
fn za_js_should_match() {
    assert!(is_match_with("za.js", "**/*", r#"{"bash":true}"#));
}

#[test]
fn ab_should_match() {
    assert!(is_match_with("ab", "**/*", r#"{"bash":true}"#));
}

#[test]
fn a_b_should_match() {
    assert!(is_match_with("a.b", "**/*", r#"{"bash":true}"#));
}

#[test]
fn foo_should_match_foo() {
    assert!(is_match_with("foo/", "foo/**/", r#"{"bash":true}"#));
}

#[test]
fn foo_bar_should_not_match_foo() {
    assert!(!is_match_with("foo/bar", "foo/**/", r#"{"bash":true}"#));
}

#[test]
fn foo_bazbar_should_not_match_foo() {
    assert!(!is_match_with("foo/bazbar", "foo/**/", r#"{"bash":true}"#));
}

#[test]
fn foo_barbar_should_not_match_foo() {
    assert!(!is_match_with("foo/barbar", "foo/**/", r#"{"bash":true}"#));
}

#[test]
fn foo_bar_baz_qux_should_not_match_foo() {
    assert!(!is_match_with(
        "foo/bar/baz/qux",
        "foo/**/",
        r#"{"bash":true}"#
    ));
}

#[test]
fn foo_bar_baz_qux_should_match_foo() {
    assert!(is_match_with(
        "foo/bar/baz/qux/",
        "foo/**/",
        r#"{"bash":true}"#
    ));
}
