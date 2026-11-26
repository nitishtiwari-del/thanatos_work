// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/dots-invalid.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn with_single_star() {
    assert!(!is_match("../abc", "*/*"));
    assert!(!is_match("../abc", "*/abc"));
    assert!(!is_match("../abc", "*/abc/*"));
}

#[test]
fn with_dot_single_star() {
    assert!(!is_match("../abc", ".*/*"));
    assert!(!is_match("../abc", ".*/abc"));
    assert!(!is_match("../abc", "*./*"));
    assert!(!is_match("../abc", "*./abc"));
}

#[test]
fn with_globstar() {
    assert!(!is_match("../abc", "**"));
    assert!(!is_match("../abc", "**/**"));
    assert!(!is_match("../abc", "**/**/**"));
    assert!(!is_match("../abc", "**/abc"));
    assert!(!is_match("../abc", "**/abc/**"));
    assert!(!is_match("../abc", "abc/**"));
    assert!(!is_match("../abc", "abc/**/**"));
    assert!(!is_match("../abc", "abc/**/**/**"));
    assert!(!is_match("../abc", "**/abc"));
    assert!(!is_match("../abc", "**/abc/**"));
    assert!(!is_match("../abc", "**/abc/**/**"));
    assert!(!is_match("../abc", "**/**/abc/**"));
    assert!(!is_match("../abc", "**/**/abc/**/**"));
}

#[test]
fn with_dot_globstar() {
    assert!(!is_match("../abc", ".**"));
    assert!(!is_match("../abc", ".**/**"));
    assert!(!is_match("../abc", ".**/abc"));
}

#[test]
fn with_globstar_dot_globstar() {
    assert!(!is_match("../abc", "*.*/**"));
    assert!(!is_match("../abc", "*.*/abc"));
}

#[test]
fn with_globstar_dot() {
    assert!(!is_match("../abc", "**./**"));
    assert!(!is_match("../abc", "**./abc"));
}

#[test]
fn with_star() {
    assert!(!is_match("/../abc", "*/*"));
    assert!(!is_match("/../abc", "/*/*"));
    assert!(!is_match("/../abc", "*/*/*"));
    assert!(!is_match("abc/../abc", "*/*/*"));
    assert!(!is_match("abc/../abc/abc", "*/*/*/*"));
}

#[test]
fn with_dot_star() {
    assert!(!is_match("/../abc", "*/.*/*"));
    assert!(!is_match("/../abc", "/.*/*"));
    assert!(!is_match("/../abc", "*/*.*/*"));
    assert!(!is_match("/../abc", "/*.*/*"));
    assert!(!is_match("/../abc", "*/*./*"));
    assert!(!is_match("/../abc", "/*./*"));
    assert!(!is_match("abc/../abc", "*/.*/*"));
    assert!(!is_match("abc/../abc", "*/*.*/*"));
    assert!(!is_match("abc/../abc", "*/*./*"));
}

#[test]
fn with_globstar_2() {
    assert!(!is_match("/../abc", "**"));
    assert!(!is_match("/../abc", "**/**"));
    assert!(!is_match("/../abc", "/**/**"));
    assert!(!is_match("/../abc", "**/**/**"));
    assert!(!is_match("abc/../abc", "**/**/**"));
    assert!(!is_match("abc/../abc/abc", "**/**/**/**"));
}

#[test]
fn with_dot_globstar_2() {
    assert!(!is_match("/../abc", "**/.**/**"));
    assert!(!is_match("/../abc", "/.**/**"));
    assert!(!is_match("abc/../abc", "**/.**/**"));
    assert!(!is_match("abc/../abc", "/.**/**"));
}

#[test]
fn with_globstar_dot_2() {
    assert!(!is_match("/../abc", "**/**./**"));
    assert!(!is_match("/../abc", "/**./**"));
    assert!(!is_match("abc/../abc", "**/**./**"));
    assert!(!is_match("abc/../abc", "/**./**"));
}

#[test]
fn with_globstar_dot_globstar_2() {
    assert!(!is_match("/../abc", "**/**.**/**"));
    assert!(!is_match("/../abc", "**/*.*/**"));
    assert!(!is_match("/../abc", "/**.**/**"));
    assert!(!is_match("/../abc", "/*.*/**"));
    assert!(!is_match("abc/../abc", "**/**.**/**"));
    assert!(!is_match("abc/../abc", "**/*.*/**"));
    assert!(!is_match("abc/../abc", "/**.**/**"));
    assert!(!is_match("abc/../abc", "/*.*/**"));
}

#[test]
fn with_single_star_2() {
    assert!(!is_match("abc/..", "*/*"));
    assert!(!is_match("abc/..", "*/*/"));
    assert!(!is_match("abc/..", "*/*/*"));
    assert!(!is_match("abc/../", "*/*"));
    assert!(!is_match("abc/../", "*/*/"));
    assert!(!is_match("abc/../", "*/*/*"));
    assert!(!is_match("abc/../abc/../", "*/*/*/*"));
    assert!(!is_match("abc/../abc/../", "*/*/*/*/"));
    assert!(!is_match("abc/../abc/abc/../", "*/*/*/*/*"));
}

#[test]
fn with_dot_star_2() {
    assert!(!is_match("abc/..", "*/.*"));
    assert!(!is_match("abc/..", "*/.*/"));
    assert!(!is_match("abc/..", "*/.*/*"));
    assert!(!is_match("abc/../", "*/.*"));
    assert!(!is_match("abc/../", "*/.*/"));
    assert!(!is_match("abc/../", "*/.*/*"));
    assert!(!is_match("abc/../abc/../", "*/.*/*/.*"));
    assert!(!is_match("abc/../abc/../", "*/.*/*/.*/"));
    assert!(!is_match("abc/../abc/abc/../", "*/.*/*/.*/*"));
}

#[test]
fn with_star_dot() {
    assert!(!is_match("abc/..", "*/*."));
    assert!(!is_match("abc/..", "*/*./"));
    assert!(!is_match("abc/..", "*/*./*"));
    assert!(!is_match("abc/../", "*/*."));
    assert!(!is_match("abc/../", "*/*./"));
    assert!(!is_match("abc/../", "*/*./*"));
    assert!(!is_match("abc/../abc/../", "*/*./*/*."));
    assert!(!is_match("abc/../abc/../", "*/*./*/*./"));
    assert!(!is_match("abc/../abc/abc/../", "*/*./*/*./*"));
}

#[test]
fn with_globstar_3() {
    assert!(!is_match("abc/..", "**/**"));
    assert!(!is_match("abc/..", "**/**/"));
    assert!(!is_match("abc/..", "**/**/**"));
    assert!(!is_match("abc/../", "**/**"));
    assert!(!is_match("abc/../", "**/**/"));
    assert!(!is_match("abc/../", "**/**/**"));
    assert!(!is_match("abc/../abc/../", "**/**/**/**"));
    assert!(!is_match("abc/../abc/../", "**/**/**/**/"));
    assert!(!is_match("abc/../abc/abc/../", "**/**/**/**/**"));
}

#[test]
fn with_dot_globstar_3() {
    assert!(!is_match("abc/..", "**/.**"));
    assert!(!is_match("abc/..", "**/.**/"));
    assert!(!is_match("abc/..", "**/.**/**"));
    assert!(!is_match("abc/../", "**/.**"));
    assert!(!is_match("abc/../", "**/.**/"));
    assert!(!is_match("abc/../", "**/.**/**"));
    assert!(!is_match("abc/../abc/../", "**/.**/**/.**"));
    assert!(!is_match("abc/../abc/../", "**/.**/**/.**/"));
    assert!(!is_match("abc/../abc/abc/../", "**/.**/**/.**/**"));
}

#[test]
fn with_globstar_dot_globstar_3() {
    assert!(!is_match("abc/..", "**/**.**"));
    assert!(!is_match("abc/..", "**/**.**/"));
    assert!(!is_match("abc/..", "**/**.**/**"));
    assert!(!is_match("abc/../", "**/**.**"));
    assert!(!is_match("abc/../", "**/**.**/"));
    assert!(!is_match("abc/../", "**/**.**/**"));
    assert!(!is_match("abc/../abc/../", "**/**.**/**/**.**"));
    assert!(!is_match("abc/../abc/../", "**/**.**/**/**.**/"));
    assert!(!is_match("abc/../abc/abc/../", "**/**.**/**/.**/**"));
}

#[test]
fn with_globstar_dot_3() {
    assert!(!is_match("abc/..", "**/**."));
    assert!(!is_match("abc/..", "**/**./"));
    assert!(!is_match("abc/..", "**/**./**"));
    assert!(!is_match("abc/../", "**/**."));
    assert!(!is_match("abc/../", "**/**./"));
    assert!(!is_match("abc/../", "**/**./**"));
    assert!(!is_match("abc/../abc/../", "**/**./**/**."));
    assert!(!is_match("abc/../abc/../", "**/**./**/**./"));
    assert!(!is_match("abc/../abc/abc/../", "**/**./**/**./**"));
}

#[test]
fn with_single_star_3() {
    assert!(!is_match_with("../abc", "*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "*/abc", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "*/abc/*", r#"{"dot":true}"#));
}

#[test]
fn with_dot_single_star_2() {
    assert!(!is_match_with("../abc", ".*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", ".*/abc", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "*./*", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "*./abc", r#"{"dot":true}"#));
}

#[test]
fn with_globstar_4() {
    assert!(!is_match_with("../abc", "**", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "**/**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "**/abc", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "**/abc/**", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "abc/**", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "abc/**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "abc/**/**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "**/abc", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "**/abc/**", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "**/abc/**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "**/**/abc/**", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "../abc",
        "**/**/abc/**/**",
        r#"{"dot":true}"#
    ));
}

#[test]
fn with_dot_globstar_4() {
    assert!(!is_match_with("../abc", ".**", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", ".**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", ".**/abc", r#"{"dot":true}"#));
}

#[test]
fn with_globstar_dot_globstar_4() {
    assert!(!is_match_with("../abc", "*.*/**", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "*.*/abc", r#"{"dot":true}"#));
}

#[test]
fn with_globstar_dot_4() {
    assert!(!is_match_with("../abc", "**./**", r#"{"dot":true}"#));
    assert!(!is_match_with("../abc", "**./abc", r#"{"dot":true}"#));
}

#[test]
fn with_star_2() {
    assert!(!is_match_with("/../abc", "*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("/../abc", "/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("/../abc", "*/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../abc", "*/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/../abc/abc",
        "*/*/*/*",
        r#"{"dot":true}"#
    ));
}

#[test]
fn with_dot_star_3() {
    assert!(!is_match_with("/../abc", "*/.*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("/../abc", "/.*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("/../abc", "*/*.*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("/../abc", "/*.*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("/../abc", "*/*./*", r#"{"dot":true}"#));
    assert!(!is_match_with("/../abc", "/*./*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../abc", "*/.*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../abc", "*/*.*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../abc", "*/*./*", r#"{"dot":true}"#));
}

#[test]
fn with_globstar_5() {
    assert!(!is_match_with("/../abc", "**", r#"{"dot":true}"#));
    assert!(!is_match_with("/../abc", "**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("/../abc", "/**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("/../abc", "**/**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../abc", "**/**/**", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/../abc/abc",
        "**/**/**/**",
        r#"{"dot":true}"#
    ));
}

#[test]
fn with_dot_globstar_5() {
    assert!(!is_match_with("/../abc", "**/.**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("/../abc", "/.**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../abc", "**/.**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../abc", "/.**/**", r#"{"dot":true}"#));
}

#[test]
fn with_globstar_dot_5() {
    assert!(!is_match_with("/../abc", "**/**./**", r#"{"dot":true}"#));
    assert!(!is_match_with("/../abc", "/**./**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../abc", "**/**./**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../abc", "/**./**", r#"{"dot":true}"#));
}

#[test]
fn with_globstar_dot_globstar_5() {
    assert!(!is_match_with("/../abc", "**/**.**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("/../abc", "**/*.*/**", r#"{"dot":true}"#));
    assert!(!is_match_with("/../abc", "/**.**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("/../abc", "/*.*/**", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/../abc",
        "**/**.**/**",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with("abc/../abc", "**/*.*/**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../abc", "/**.**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../abc", "/*.*/**", r#"{"dot":true}"#));
}

#[test]
fn with_single_star_4() {
    assert!(!is_match_with("abc/..", "*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/..", "*/*/", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/..", "*/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "*/*/", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "*/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/../abc/../",
        "*/*/*/*",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "*/*/*/*/",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "*/*/*/*/*",
        r#"{"dot":true}"#
    ));
}

#[test]
fn with_dot_star_4() {
    assert!(!is_match_with("abc/..", "*/.*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/..", "*/.*/", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/..", "*/.*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "*/.*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "*/.*/", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "*/.*/*", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/../abc/../",
        "*/.*/*/.*",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "*/.*/*/.*/",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "*/.*/*/.*/*",
        r#"{"dot":true}"#
    ));
}

#[test]
fn with_star_dot_2() {
    assert!(!is_match_with("abc/..", "*/*.", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/..", "*/*./", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/..", "*/*./*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "*/*.", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "*/*./", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "*/*./*", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/../abc/../",
        "*/*./*/*.",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "*/*./*/*./",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "*/*./*/*./*",
        r#"{"dot":true}"#
    ));
}

#[test]
fn with_globstar_6() {
    assert!(!is_match_with("abc/..", "**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/..", "**/**/", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/..", "**/**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "**/**/", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "**/**/**", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/**/**/**",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/**/**/**/",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "**/**/**/**/**",
        r#"{"dot":true}"#
    ));
}

#[test]
fn with_dot_globstar_6() {
    assert!(!is_match_with("abc/..", "**/.**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/..", "**/.**/", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/..", "**/.**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "**/.**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "**/.**/", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "**/.**/**", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/.**/**/.**",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/.**/**/.**/",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "**/.**/**/.**/**",
        r#"{"dot":true}"#
    ));
}

#[test]
fn with_globstar_dot_globstar_6() {
    assert!(!is_match_with("abc/..", "**/**.**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/..", "**/**.**/", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/..", "**/**.**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "**/**.**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "**/**.**/", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "**/**.**/**", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/**.**/**/**.**",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/**.**/**/**.**/",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "**/**.**/**/.**/**",
        r#"{"dot":true}"#
    ));
}

#[test]
fn with_globstar_dot_6() {
    assert!(!is_match_with("abc/..", "**/**.", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/..", "**/**./", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/..", "**/**./**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "**/**.", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "**/**./", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/../", "**/**./**", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/**./**/**.",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/**./**/**./",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "**/**./**/**./**",
        r#"{"dot":true}"#
    ));
}

#[test]
fn with_single_star_5() {
    assert!(!is_match_with("../abc", "*/*", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with(
        "../abc",
        "*/abc",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "*/abc/*",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_single_star_3() {
    assert!(!is_match_with(
        "../abc",
        ".*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        ".*/abc",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "*./*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "*./abc",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_7() {
    assert!(!is_match_with("../abc", "**", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with(
        "../abc",
        "**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "**/**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "**/abc",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "**/abc/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "abc/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "abc/**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "abc/**/**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "**/abc",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "**/abc/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "**/abc/**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "**/**/abc/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "**/**/abc/**/**",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_globstar_7() {
    assert!(!is_match_with("../abc", ".**", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with(
        "../abc",
        ".**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        ".**/abc",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_globstar_7() {
    assert!(!is_match_with(
        "../abc",
        "*.*/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "*.*/abc",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_7() {
    assert!(!is_match_with(
        "../abc",
        "**./**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "**./abc",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_star_3() {
    assert!(!is_match_with(
        "/../abc",
        "*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "/*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "*/*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "*/*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc",
        "*/*/*/*",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_star_5() {
    assert!(!is_match_with(
        "/../abc",
        "*/.*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "/.*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "*/*.*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "/*.*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "*/*./*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "/*./*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "*/.*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "*/*.*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "*/*./*",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_8() {
    assert!(!is_match_with("/../abc", "**", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with(
        "/../abc",
        "**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "/**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "**/**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "**/**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc",
        "**/**/**/**",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_globstar_8() {
    assert!(!is_match_with(
        "/../abc",
        "**/.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "/.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "**/.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "/.**/**",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_8() {
    assert!(!is_match_with(
        "/../abc",
        "**/**./**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "/**./**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "**/**./**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "/**./**",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_globstar_8() {
    assert!(!is_match_with(
        "/../abc",
        "**/**.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "**/*.*/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "/**.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "/*.*/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "**/**.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "**/*.*/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "/**.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "/*.*/**",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_single_star_6() {
    assert!(!is_match_with("abc/..", "*/*", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with(
        "abc/..",
        "*/*/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "*/*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "*/*/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "*/*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "*/*/*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "*/*/*/*/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "*/*/*/*/*",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_star_6() {
    assert!(!is_match_with(
        "abc/..",
        "*/.*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "*/.*/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "*/.*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "*/.*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "*/.*/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "*/.*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "*/.*/*/.*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "*/.*/*/.*/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "*/.*/*/.*/*",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_star_dot_3() {
    assert!(!is_match_with(
        "abc/..",
        "*/*.",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "*/*./",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "*/*./*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "*/*.",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "*/*./",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "*/*./*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "*/*./*/*.",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "*/*./*/*./",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "*/*./*/*./*",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_9() {
    assert!(!is_match_with(
        "abc/..",
        "**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "**/**/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "**/**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/**/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/**/**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/**/**/**/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "**/**/**/**/**",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_globstar_9() {
    assert!(!is_match_with(
        "abc/..",
        "**/.**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "**/.**/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "**/.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/.**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/.**/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/.**/**/.**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/.**/**/.**/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "**/.**/**/.**/**",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_globstar_9() {
    assert!(!is_match_with(
        "abc/..",
        "**/**.**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "**/**.**/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "**/**.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/**.**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/**.**/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/**.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/**.**/**/**.**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/**.**/**/**.**/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "**/**.**/**/.**/**",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_9() {
    assert!(!is_match_with(
        "abc/..",
        "**/**.",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "**/**./",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "**/**./**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/**.",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/**./",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/**./**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/**./**/**.",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/**./**/**./",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "**/**./**/**./**",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_single_star_7() {
    assert!(!is_match_with(
        "../abc",
        "*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "*/abc",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "*/abc/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_single_star_4() {
    assert!(!is_match_with(
        "../abc",
        ".*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        ".*/abc",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "*./*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "*./abc",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_10() {
    assert!(!is_match_with(
        "../abc",
        "**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "**/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "**/abc",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "**/abc/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "abc/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "abc/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "abc/**/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "**/abc",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "**/abc/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "**/abc/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "**/**/abc/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "**/**/abc/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_globstar_10() {
    assert!(!is_match_with(
        "../abc",
        ".**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        ".**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        ".**/abc",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_globstar_10() {
    assert!(!is_match_with(
        "../abc",
        "*.*/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "*.*/abc",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_10() {
    assert!(!is_match_with(
        "../abc",
        "**./**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "../abc",
        "**./abc",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_star_4() {
    assert!(!is_match_with(
        "/../abc",
        "*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "/*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "*/*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "*/*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc",
        "*/*/*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_star_7() {
    assert!(!is_match_with(
        "/../abc",
        "*/.*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "/.*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "*/*.*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "/*.*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "*/*./*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "/*./*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "*/.*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "*/*.*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "*/*./*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_11() {
    assert!(!is_match_with(
        "/../abc",
        "**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "**/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "**/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc",
        "**/**/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_globstar_11() {
    assert!(!is_match_with(
        "/../abc",
        "**/.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "/.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "**/.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "/.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_11() {
    assert!(!is_match_with(
        "/../abc",
        "**/**./**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "/**./**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "**/**./**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "/**./**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_globstar_11() {
    assert!(!is_match_with(
        "/../abc",
        "**/**.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "**/*.*/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "/**.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/../abc",
        "/*.*/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "**/**.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "**/*.*/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "/**.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc",
        "/*.*/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_single_star_8() {
    assert!(!is_match_with(
        "abc/..",
        "*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "*/*/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "*/*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "*/*/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "*/*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "*/*/*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "*/*/*/*/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "*/*/*/*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_star_8() {
    assert!(!is_match_with(
        "abc/..",
        "*/.*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "*/.*/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "*/.*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "*/.*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "*/.*/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "*/.*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "*/.*/*/.*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "*/.*/*/.*/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "*/.*/*/.*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_star_dot_4() {
    assert!(!is_match_with(
        "abc/..",
        "*/*.",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "*/*./",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "*/*./*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "*/*.",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "*/*./",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "*/*./*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "*/*./*/*.",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "*/*./*/*./",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "*/*./*/*./*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_12() {
    assert!(!is_match_with(
        "abc/..",
        "**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "**/**/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "**/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/**/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/**/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/**/**/**/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "**/**/**/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_globstar_12() {
    assert!(!is_match_with(
        "abc/..",
        "**/.**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "**/.**/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "**/.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/.**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/.**/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/.**/**/.**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/.**/**/.**/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "**/.**/**/.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_globstar_12() {
    assert!(!is_match_with(
        "abc/..",
        "**/**.**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "**/**.**/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "**/**.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/**.**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/**.**/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/**.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/**.**/**/**.**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/**.**/**/**.**/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "**/**.**/**/.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_12() {
    assert!(!is_match_with(
        "abc/..",
        "**/**.",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "**/**./",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/..",
        "**/**./**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/**.",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/**./",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../",
        "**/**./**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/**./**/**.",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/../",
        "**/**./**/**./",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/../abc/abc/../",
        "**/**./**/**./**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_single_star_9() {
    assert!(!is_match("./abc", "*"));
    assert!(!is_match("./abc", "*/*"));
    assert!(!is_match("./abc", "*/abc"));
    assert!(!is_match("./abc", "*/abc/*"));
}

#[test]
fn with_dot_single_star_5() {
    assert!(!is_match("./abc", ".*/*"));
    assert!(!is_match("./abc", ".*/abc"));
    assert!(!is_match("./abc", "*./*"));
    assert!(!is_match("./abc", "*./abc"));
}

#[test]
fn with_globstar_13() {
    assert!(!is_match("./abc", "**"));
    assert!(!is_match("./abc", "**/**"));
    assert!(!is_match("./abc", "**/**/**"));
    assert!(!is_match("./abc", "**/abc"));
    assert!(!is_match("./abc", "**/abc/**"));
    assert!(!is_match("./abc", "abc/**"));
    assert!(!is_match("./abc", "abc/**/**"));
    assert!(!is_match("./abc", "abc/**/**/**"));
    assert!(!is_match("./abc", "**/abc"));
    assert!(!is_match("./abc", "**/abc/**"));
    assert!(!is_match("./abc", "**/abc/**/**"));
    assert!(!is_match("./abc", "**/**/abc/**"));
    assert!(!is_match("./abc", "**/**/abc/**/**"));
}

#[test]
fn with_dot_globstar_13() {
    assert!(!is_match("./abc", ".**"));
    assert!(!is_match("./abc", ".**/**"));
    assert!(!is_match("./abc", ".**/abc"));
}

#[test]
fn with_globstar_dot_globstar_13() {
    assert!(!is_match("./abc", "*.*/**"));
    assert!(!is_match("./abc", "*.*/abc"));
}

#[test]
fn with_globstar_dot_13() {
    assert!(!is_match("./abc", "**./**"));
    assert!(!is_match("./abc", "**./abc"));
}

#[test]
fn with_star_5() {
    assert!(!is_match("/./abc", "*/*"));
    assert!(!is_match("/./abc", "/*/*"));
    assert!(!is_match("/./abc", "*/*/*"));
    assert!(!is_match("abc/./abc", "*/*/*"));
    assert!(!is_match("abc/./abc/abc", "*/*/*/*"));
}

#[test]
fn with_dot_star_9() {
    assert!(!is_match("/./abc", "*/.*/*"));
    assert!(!is_match("/./abc", "/.*/*"));
    assert!(!is_match("/./abc", "*/*.*/*"));
    assert!(!is_match("/./abc", "/*.*/*"));
    assert!(!is_match("/./abc", "*/*./*"));
    assert!(!is_match("/./abc", "/*./*"));
    assert!(!is_match("abc/./abc", "*/.*/*"));
    assert!(!is_match("abc/./abc", "*/*.*/*"));
    assert!(!is_match("abc/./abc", "*/*./*"));
}

#[test]
fn with_globstar_14() {
    assert!(!is_match("/./abc", "**"));
    assert!(!is_match("/./abc", "**/**"));
    assert!(!is_match("/./abc", "/**/**"));
    assert!(!is_match("/./abc", "**/**/**"));
    assert!(!is_match("abc/./abc", "**/**/**"));
    assert!(!is_match("abc/./abc/abc", "**/**/**/**"));
}

#[test]
fn with_dot_globstar_14() {
    assert!(!is_match("/./abc", "**/.**/**"));
    assert!(!is_match("/./abc", "/.**/**"));
    assert!(!is_match("abc/./abc", "**/.**/**"));
    assert!(!is_match("abc/./abc", "/.**/**"));
}

#[test]
fn with_globstar_dot_14() {
    assert!(!is_match("/./abc", "**/**./**"));
    assert!(!is_match("/./abc", "/**./**"));
    assert!(!is_match("abc/./abc", "**/**./**"));
    assert!(!is_match("abc/./abc", "/**./**"));
}

#[test]
fn with_globstar_dot_globstar_14() {
    assert!(!is_match("/./abc", "**/**.**/**"));
    assert!(!is_match("/./abc", "**/*.*/**"));
    assert!(!is_match("/./abc", "/**.**/**"));
    assert!(!is_match("/./abc", "/*.*/**"));
    assert!(!is_match("abc/./abc", "**/**.**/**"));
    assert!(!is_match("abc/./abc", "**/*.*/**"));
    assert!(!is_match("abc/./abc", "/**.**/**"));
    assert!(!is_match("abc/./abc", "/*.*/**"));
}

#[test]
fn with_single_star_10() {
    assert!(!is_match("abc/.", "*/*"));
    assert!(!is_match("abc/.", "*/*/"));
    assert!(!is_match("abc/.", "*/*/*"));
    assert!(!is_match("abc/./", "*/*"));
    assert!(!is_match("abc/./", "*/*/"));
    assert!(!is_match("abc/./", "*/*/*"));
    assert!(!is_match("abc/./abc/./", "*/*/*/*"));
    assert!(!is_match("abc/./abc/./", "*/*/*/*/"));
    assert!(!is_match("abc/./abc/abc/./", "*/*/*/*/*"));
}

#[test]
fn with_dot_star_10() {
    assert!(!is_match("abc/.", "*/.*"));
    assert!(!is_match("abc/.", "*/.*/"));
    assert!(!is_match("abc/.", "*/.*/*"));
    assert!(!is_match("abc/./", "*/.*"));
    assert!(!is_match("abc/./", "*/.*/"));
    assert!(!is_match("abc/./", "*/.*/*"));
    assert!(!is_match("abc/./abc/./", "*/.*/*/.*"));
    assert!(!is_match("abc/./abc/./", "*/.*/*/.*/"));
    assert!(!is_match("abc/./abc/abc/./", "*/.*/*/.*/*"));
}

#[test]
fn with_star_dot_5() {
    assert!(!is_match("abc/.", "*/*."));
    assert!(!is_match("abc/.", "*/*./"));
    assert!(!is_match("abc/.", "*/*./*"));
    assert!(!is_match("abc/./", "*/*."));
    assert!(!is_match("abc/./", "*/*./"));
    assert!(!is_match("abc/./", "*/*./*"));
    assert!(!is_match("abc/./abc/./", "*/*./*/*."));
    assert!(!is_match("abc/./abc/./", "*/*./*/*./"));
    assert!(!is_match("abc/./abc/abc/./", "*/*./*/*./*"));
}

#[test]
fn with_globstar_15() {
    assert!(!is_match("abc/.", "**/**"));
    assert!(!is_match("abc/.", "**/**/"));
    assert!(!is_match("abc/.", "**/**/**"));
    assert!(!is_match("abc/./", "**/**"));
    assert!(!is_match("abc/./", "**/**/"));
    assert!(!is_match("abc/./", "**/**/**"));
    assert!(!is_match("abc/./abc/./", "**/**/**/**"));
    assert!(!is_match("abc/./abc/./", "**/**/**/**/"));
    assert!(!is_match("abc/./abc/abc/./", "**/**/**/**/**"));
}

#[test]
fn with_dot_globstar_15() {
    assert!(!is_match("abc/.", "**/.**"));
    assert!(!is_match("abc/.", "**/.**/"));
    assert!(!is_match("abc/.", "**/.**/**"));
    assert!(!is_match("abc/./", "**/.**"));
    assert!(!is_match("abc/./", "**/.**/"));
    assert!(!is_match("abc/./", "**/.**/**"));
    assert!(!is_match("abc/./abc/./", "**/.**/**/.**"));
    assert!(!is_match("abc/./abc/./", "**/.**/**/.**/"));
    assert!(!is_match("abc/./abc/abc/./", "**/.**/**/.**/**"));
}

#[test]
fn with_globstar_dot_globstar_15() {
    assert!(!is_match("abc/.", "**/**.**"));
    assert!(!is_match("abc/.", "**/**.**/"));
    assert!(!is_match("abc/.", "**/**.**/**"));
    assert!(!is_match("abc/./", "**/**.**"));
    assert!(!is_match("abc/./", "**/**.**/"));
    assert!(!is_match("abc/./", "**/**.**/**"));
    assert!(!is_match("abc/./abc/./", "**/**.**/**/**.**"));
    assert!(!is_match("abc/./abc/./", "**/**.**/**/**.**/"));
    assert!(!is_match("abc/./abc/abc/./", "**/**.**/**/.**/**"));
}

#[test]
fn with_globstar_dot_15() {
    assert!(!is_match("abc/.", "**/**."));
    assert!(!is_match("abc/.", "**/**./"));
    assert!(!is_match("abc/.", "**/**./**"));
    assert!(!is_match("abc/./", "**/**."));
    assert!(!is_match("abc/./", "**/**./"));
    assert!(!is_match("abc/./", "**/**./**"));
    assert!(!is_match("abc/./abc/./", "**/**./**/**."));
    assert!(!is_match("abc/./abc/./", "**/**./**/**./"));
    assert!(!is_match("abc/./abc/abc/./", "**/**./**/**./**"));
}

#[test]
fn with_single_star_11() {
    assert!(!is_match_with("./abc", "*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("./abc", "*/abc", r#"{"dot":true}"#));
    assert!(!is_match_with("./abc", "*/abc/*", r#"{"dot":true}"#));
}

#[test]
fn with_dot_single_star_6() {
    assert!(!is_match_with("./abc", ".*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("./abc", ".*/abc", r#"{"dot":true}"#));
    assert!(!is_match_with("./abc", "*./*", r#"{"dot":true}"#));
    assert!(!is_match_with("./abc", "*./abc", r#"{"dot":true}"#));
}

#[test]
fn with_globstar_16() {
    assert!(!is_match_with("./abc", "**", r#"{"dot":true}"#));
    assert!(!is_match_with("./abc", "**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("./abc", "**/**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("./abc", "**/abc", r#"{"dot":true}"#));
    assert!(!is_match_with("./abc", "**/abc/**", r#"{"dot":true}"#));
    assert!(!is_match_with("./abc", "abc/**", r#"{"dot":true}"#));
    assert!(!is_match_with("./abc", "abc/**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("./abc", "abc/**/**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("./abc", "**/abc", r#"{"dot":true}"#));
    assert!(!is_match_with("./abc", "**/abc/**", r#"{"dot":true}"#));
    assert!(!is_match_with("./abc", "**/abc/**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("./abc", "**/**/abc/**", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "./abc",
        "**/**/abc/**/**",
        r#"{"dot":true}"#
    ));
}

#[test]
fn with_dot_globstar_16() {
    assert!(!is_match_with("./abc", ".**", r#"{"dot":true}"#));
    assert!(!is_match_with("./abc", ".**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("./abc", ".**/abc", r#"{"dot":true}"#));
}

#[test]
fn with_globstar_dot_globstar_16() {
    assert!(!is_match_with("./abc", "*.*/**", r#"{"dot":true}"#));
    assert!(!is_match_with("./abc", "*.*/abc", r#"{"dot":true}"#));
}

#[test]
fn with_globstar_dot_16() {
    assert!(!is_match_with("./abc", "**./**", r#"{"dot":true}"#));
    assert!(!is_match_with("./abc", "**./abc", r#"{"dot":true}"#));
}

#[test]
fn with_star_6() {
    assert!(!is_match_with("/./abc", "*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("/./abc", "/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("/./abc", "*/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./abc", "*/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/./abc/abc",
        "*/*/*/*",
        r#"{"dot":true}"#
    ));
}

#[test]
fn with_dot_star_11() {
    assert!(!is_match_with("/./abc", "*/.*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("/./abc", "/.*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("/./abc", "*/*.*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("/./abc", "/*.*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("/./abc", "*/*./*", r#"{"dot":true}"#));
    assert!(!is_match_with("/./abc", "/*./*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./abc", "*/.*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./abc", "*/*.*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./abc", "*/*./*", r#"{"dot":true}"#));
}

#[test]
fn with_globstar_17() {
    assert!(!is_match_with("/./abc", "**", r#"{"dot":true}"#));
    assert!(!is_match_with("/./abc", "**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("/./abc", "/**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("/./abc", "**/**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./abc", "**/**/**", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/./abc/abc",
        "**/**/**/**",
        r#"{"dot":true}"#
    ));
}

#[test]
fn with_dot_globstar_17() {
    assert!(!is_match_with("/./abc", "**/.**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("/./abc", "/.**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./abc", "**/.**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./abc", "/.**/**", r#"{"dot":true}"#));
}

#[test]
fn with_globstar_dot_17() {
    assert!(!is_match_with("/./abc", "**/**./**", r#"{"dot":true}"#));
    assert!(!is_match_with("/./abc", "/**./**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./abc", "**/**./**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./abc", "/**./**", r#"{"dot":true}"#));
}

#[test]
fn with_globstar_dot_globstar_17() {
    assert!(!is_match_with("/./abc", "**/**.**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("/./abc", "**/*.*/**", r#"{"dot":true}"#));
    assert!(!is_match_with("/./abc", "/**.**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("/./abc", "/*.*/**", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/./abc",
        "**/**.**/**",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with("abc/./abc", "**/*.*/**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./abc", "/**.**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./abc", "/*.*/**", r#"{"dot":true}"#));
}

#[test]
fn with_single_star_12() {
    assert!(!is_match_with("abc/.", "*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/.", "*/*/", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/.", "*/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "*/*/", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "*/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./abc/./", "*/*/*/*", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/./abc/./",
        "*/*/*/*/",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "*/*/*/*/*",
        r#"{"dot":true}"#
    ));
}

#[test]
fn with_dot_star_12() {
    assert!(!is_match_with("abc/.", "*/.*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/.", "*/.*/", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/.", "*/.*/*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "*/.*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "*/.*/", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "*/.*/*", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/./abc/./",
        "*/.*/*/.*",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "*/.*/*/.*/",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "*/.*/*/.*/*",
        r#"{"dot":true}"#
    ));
}

#[test]
fn with_star_dot_6() {
    assert!(!is_match_with("abc/.", "*/*.", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/.", "*/*./", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/.", "*/*./*", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "*/*.", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "*/*./", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "*/*./*", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/./abc/./",
        "*/*./*/*.",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "*/*./*/*./",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "*/*./*/*./*",
        r#"{"dot":true}"#
    ));
}

#[test]
fn with_globstar_18() {
    assert!(!is_match_with("abc/.", "**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/.", "**/**/", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/.", "**/**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "**/**/", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "**/**/**", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/**/**/**",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/**/**/**/",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "**/**/**/**/**",
        r#"{"dot":true}"#
    ));
}

#[test]
fn with_dot_globstar_18() {
    assert!(!is_match_with("abc/.", "**/.**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/.", "**/.**/", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/.", "**/.**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "**/.**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "**/.**/", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "**/.**/**", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/.**/**/.**",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/.**/**/.**/",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "**/.**/**/.**/**",
        r#"{"dot":true}"#
    ));
}

#[test]
fn with_globstar_dot_globstar_18() {
    assert!(!is_match_with("abc/.", "**/**.**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/.", "**/**.**/", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/.", "**/**.**/**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "**/**.**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "**/**.**/", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "**/**.**/**", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/**.**/**/**.**",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/**.**/**/**.**/",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "**/**.**/**/.**/**",
        r#"{"dot":true}"#
    ));
}

#[test]
fn with_globstar_dot_18() {
    assert!(!is_match_with("abc/.", "**/**.", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/.", "**/**./", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/.", "**/**./**", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "**/**.", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "**/**./", r#"{"dot":true}"#));
    assert!(!is_match_with("abc/./", "**/**./**", r#"{"dot":true}"#));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/**./**/**.",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/**./**/**./",
        r#"{"dot":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "**/**./**/**./**",
        r#"{"dot":true}"#
    ));
}

#[test]
fn with_single_star_13() {
    assert!(!is_match_with("./abc", "*/*", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with(
        "./abc",
        "*/abc",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "*/abc/*",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_single_star_7() {
    assert!(!is_match_with("./abc", ".*/*", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with(
        "./abc",
        ".*/abc",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with("./abc", "*./*", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with(
        "./abc",
        "*./abc",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_19() {
    assert!(!is_match_with("./abc", "**", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with(
        "./abc",
        "**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "**/**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "**/abc",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "**/abc/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "abc/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "abc/**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "abc/**/**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "**/abc",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "**/abc/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "**/abc/**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "**/**/abc/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "**/**/abc/**/**",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_globstar_19() {
    assert!(!is_match_with("./abc", ".**", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with(
        "./abc",
        ".**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        ".**/abc",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_globstar_19() {
    assert!(!is_match_with(
        "./abc",
        "*.*/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "*.*/abc",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_19() {
    assert!(!is_match_with(
        "./abc",
        "**./**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "**./abc",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_star_7() {
    assert!(!is_match_with("/./abc", "*/*", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with(
        "/./abc",
        "/*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "*/*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "*/*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc",
        "*/*/*/*",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_star_13() {
    assert!(!is_match_with(
        "/./abc",
        "*/.*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "/.*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "*/*.*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "/*.*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "*/*./*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "/*./*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "*/.*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "*/*.*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "*/*./*",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_20() {
    assert!(!is_match_with("/./abc", "**", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with(
        "/./abc",
        "**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "/**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "**/**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "**/**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc",
        "**/**/**/**",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_globstar_20() {
    assert!(!is_match_with(
        "/./abc",
        "**/.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "/.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "**/.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "/.**/**",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_20() {
    assert!(!is_match_with(
        "/./abc",
        "**/**./**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "/**./**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "**/**./**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "/**./**",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_globstar_20() {
    assert!(!is_match_with(
        "/./abc",
        "**/**.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "**/*.*/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "/**.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "/*.*/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "**/**.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "**/*.*/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "/**.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "/*.*/**",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_single_star_14() {
    assert!(!is_match_with("abc/.", "*/*", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with("abc/.", "*/*/", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with(
        "abc/.",
        "*/*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with("abc/./", "*/*", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with(
        "abc/./",
        "*/*/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "*/*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "*/*/*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "*/*/*/*/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "*/*/*/*/*",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_star_14() {
    assert!(!is_match_with("abc/.", "*/.*", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with(
        "abc/.",
        "*/.*/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "*/.*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "*/.*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "*/.*/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "*/.*/*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "*/.*/*/.*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "*/.*/*/.*/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "*/.*/*/.*/*",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_star_dot_7() {
    assert!(!is_match_with("abc/.", "*/*.", r#"{"strictSlashes":true}"#));
    assert!(!is_match_with(
        "abc/.",
        "*/*./",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "*/*./*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "*/*.",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "*/*./",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "*/*./*",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "*/*./*/*.",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "*/*./*/*./",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "*/*./*/*./*",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_21() {
    assert!(!is_match_with(
        "abc/.",
        "**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "**/**/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "**/**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/**/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/**/**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/**/**/**/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "**/**/**/**/**",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_globstar_21() {
    assert!(!is_match_with(
        "abc/.",
        "**/.**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "**/.**/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "**/.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/.**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/.**/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/.**/**/.**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/.**/**/.**/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "**/.**/**/.**/**",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_globstar_21() {
    assert!(!is_match_with(
        "abc/.",
        "**/**.**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "**/**.**/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "**/**.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/**.**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/**.**/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/**.**/**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/**.**/**/**.**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/**.**/**/**.**/",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "**/**.**/**/.**/**",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_21() {
    assert!(!is_match_with(
        "abc/.",
        "**/**.",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "**/**./",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "**/**./**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/**.",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/**./",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/**./**",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/**./**/**.",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/**./**/**./",
        r#"{"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "**/**./**/**./**",
        r#"{"strictSlashes":true}"#
    ));
}

#[test]
fn with_single_star_15() {
    assert!(!is_match_with(
        "./abc",
        "*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "*/abc",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "*/abc/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_single_star_8() {
    assert!(!is_match_with(
        "./abc",
        ".*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        ".*/abc",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "*./*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "*./abc",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_22() {
    assert!(!is_match_with(
        "./abc",
        "**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "**/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "**/abc",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "**/abc/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "abc/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "abc/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "abc/**/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "**/abc",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "**/abc/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "**/abc/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "**/**/abc/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "**/**/abc/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_globstar_22() {
    assert!(!is_match_with(
        "./abc",
        ".**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        ".**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        ".**/abc",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_globstar_22() {
    assert!(!is_match_with(
        "./abc",
        "*.*/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "*.*/abc",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_22() {
    assert!(!is_match_with(
        "./abc",
        "**./**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "./abc",
        "**./abc",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_star_8() {
    assert!(!is_match_with(
        "/./abc",
        "*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "/*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "*/*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "*/*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc",
        "*/*/*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_star_15() {
    assert!(!is_match_with(
        "/./abc",
        "*/.*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "/.*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "*/*.*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "/*.*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "*/*./*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "/*./*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "*/.*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "*/*.*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "*/*./*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_23() {
    assert!(!is_match_with(
        "/./abc",
        "**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "**/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "**/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc",
        "**/**/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_globstar_23() {
    assert!(!is_match_with(
        "/./abc",
        "**/.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "/.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "**/.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "/.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_23() {
    assert!(!is_match_with(
        "/./abc",
        "**/**./**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "/**./**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "**/**./**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "/**./**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_globstar_23() {
    assert!(!is_match_with(
        "/./abc",
        "**/**.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "**/*.*/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "/**.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "/./abc",
        "/*.*/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "**/**.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "**/*.*/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "/**.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc",
        "/*.*/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_single_star_16() {
    assert!(!is_match_with(
        "abc/.",
        "*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "*/*/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "*/*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "*/*/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "*/*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "*/*/*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "*/*/*/*/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "*/*/*/*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_star_16() {
    assert!(!is_match_with(
        "abc/.",
        "*/.*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "*/.*/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "*/.*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "*/.*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "*/.*/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "*/.*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "*/.*/*/.*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "*/.*/*/.*/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "*/.*/*/.*/*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_star_dot_8() {
    assert!(!is_match_with(
        "abc/.",
        "*/*.",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "*/*./",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "*/*./*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "*/*.",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "*/*./",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "*/*./*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "*/*./*/*.",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "*/*./*/*./",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "*/*./*/*./*",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_24() {
    assert!(!is_match_with(
        "abc/.",
        "**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "**/**/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "**/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/**/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/**/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/**/**/**/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "**/**/**/**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_dot_globstar_24() {
    assert!(!is_match_with(
        "abc/.",
        "**/.**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "**/.**/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "**/.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/.**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/.**/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/.**/**/.**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/.**/**/.**/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "**/.**/**/.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_globstar_24() {
    assert!(!is_match_with(
        "abc/.",
        "**/**.**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "**/**.**/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "**/**.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/**.**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/**.**/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/**.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/**.**/**/**.**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/**.**/**/**.**/",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "**/**.**/**/.**/**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}

#[test]
fn with_globstar_dot_24() {
    assert!(!is_match_with(
        "abc/.",
        "**/**.",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "**/**./",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/.",
        "**/**./**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/**.",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/**./",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./",
        "**/**./**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/**./**/**.",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/./",
        "**/**./**/**./",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
    assert!(!is_match_with(
        "abc/./abc/abc/./",
        "**/**./**/**./**",
        r#"{"dot":true,"strictSlashes":true}"#
    ));
}
