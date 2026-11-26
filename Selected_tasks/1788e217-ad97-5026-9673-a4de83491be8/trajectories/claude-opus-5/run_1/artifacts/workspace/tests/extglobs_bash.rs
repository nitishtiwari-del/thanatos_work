// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/extglobs-bash.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_not_match_empty_string_with_0_1_3_5_7_9() {
    assert!(!is_match_with(
        "",
        "*(0|1|3|5|7|9)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_not_match_a_b() {
    assert!(!is_match_with(
        "*(a|b[)",
        "*(a|b\\[)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_not_match_a_b_2() {
    assert!(!is_match_with(
        "*(a|b[)",
        "\\*\\(a|b\\[\\)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn should_match() {
    assert!(is_match_with(
        "***",
        "\\*\\*\\*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn adobe_courier_bold_o_normal_12_120_75_75_70_iso8859_1_should_not_match() {
    assert!(!is_match_with(
        "-adobe-courier-bold-o-normal--12-120-75-75-/-70-iso8859-1",
        "-*-*-*-*-*-*-12-*-*-*-m-*-*-*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn adobe_courier_bold_o_normal_12_120_75_75_m_70_iso8859_1_should_match_1() {
    assert!(is_match_with(
        "-adobe-courier-bold-o-normal--12-120-75-75-m-70-iso8859-1",
        "-*-*-*-*-*-*-12-*-*-*-m-*-*-*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn adobe_courier_bold_o_normal_12_120_75_75_x_70_iso8859_1_should_not_mat() {
    assert!(!is_match_with(
        "-adobe-courier-bold-o-normal--12-120-75-75-X-70-iso8859-1",
        "-*-*-*-*-*-*-12-*-*-*-m-*-*-*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn dev_udp_129_22_8_102_45_should_match_dev_tcp_udp() {
    assert!(is_match_with(
        "/dev/udp/129.22.8.102/45",
        "/dev\\/@(tcp|udp)\\/*\\/*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn x_y_z_should_match_x_y_z() {
    assert!(is_match_with(
        "/x/y/z",
        "/x/y/z",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn n0377_should_match_0_7() {
    assert!(is_match_with(
        "0377",
        "+([0-7])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn n07_should_match_0_7() {
    assert!(is_match_with(
        "07",
        "+([0-7])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn n09_should_not_match_0_7() {
    assert!(!is_match_with(
        "09",
        "+([0-7])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn n1_should_match_0_1_9_0_9() {
    assert!(is_match_with(
        "1",
        "0|[1-9]*([0-9])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn n12_should_match_0_1_9_0_9() {
    assert!(is_match_with(
        "12",
        "0|[1-9]*([0-9])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn n123abc_should_not_match_a_b() {
    assert!(!is_match_with(
        "123abc",
        "(a+|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn n123abc_should_not_match_a_b_2() {
    assert!(!is_match_with(
        "123abc",
        "(a+|b)+",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn n123abc_should_match_a_bc() {
    assert!(is_match_with(
        "123abc",
        "*?(a)bc",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn n123abc_should_not_match_a_b_foo_bar_d() {
    assert!(!is_match_with(
        "123abc",
        "a(b*(foo|bar))d",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn n123abc_should_not_match_ab_e_f() {
    assert!(!is_match_with(
        "123abc",
        "ab*(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn n123abc_should_not_match_ab() {
    assert!(!is_match_with(
        "123abc",
        "ab**",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn n123abc_should_not_match_ab_e_f_2() {
    assert!(!is_match_with(
        "123abc",
        "ab**(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn n123abc_should_not_match_ab_e_f_g() {
    assert!(!is_match_with(
        "123abc",
        "ab**(e|f)g",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn n123abc_should_not_match_ab_ef() {
    assert!(!is_match_with(
        "123abc",
        "ab***ef",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn n123abc_should_not_match_ab_e_f_3() {
    assert!(!is_match_with(
        "123abc",
        "ab*+(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn n123abc_should_not_match_ab_d_e_f() {
    assert!(!is_match_with(
        "123abc",
        "ab*d+(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn n123abc_should_not_match_ab_e_f_4() {
    assert!(!is_match_with(
        "123abc",
        "ab?*(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn n12abc_should_not_match_0_1_9_0_9() {
    assert!(!is_match_with(
        "12abc",
        "0|[1-9]*([0-9])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn n137577991_should_match_0_1_3_5_7_9() {
    assert!(is_match_with(
        "137577991",
        "*(0|1|3|5|7|9)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn n2468_should_not_match_0_1_3_5_7_9() {
    assert!(!is_match_with(
        "2468",
        "*(0|1|3|5|7|9)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_match_b() {
    assert!(is_match_with(
        "?a?b",
        "\\??\\?b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_c_should_not_match_abc() {
    assert!(!is_match_with(
        "\\a\\b\\c",
        "abc",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_should_match_a_b_c() {
    assert!(is_match_with(
        "a",
        "!(*.a|*.b|*.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_should_not_match_a() {
    assert!(!is_match_with(
        "a",
        "!(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_should_not_match_a_2() {
    assert!(!is_match_with(
        "a",
        "!(a)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_should_match_a() {
    assert!(is_match_with("a", "(a)", r#"{"bash":true,"windows":true}"#));
}

#[test]
fn a_should_not_match_b() {
    assert!(!is_match_with(
        "a",
        "(b)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_should_match_a_2() {
    assert!(is_match_with(
        "a",
        "*(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_should_match_a_3() {
    assert!(is_match_with(
        "a",
        "+(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_should_match() {
    assert!(is_match_with("a", "?", r#"{"bash":true,"windows":true}"#));
}

#[test]
fn a_should_match_a_b() {
    assert!(is_match_with(
        "a",
        "?(a|b)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_should_not_match() {
    assert!(!is_match_with("a", "??", r#"{"bash":true,"windows":true}"#));
}

#[test]
fn a_should_match_a_b_2() {
    assert!(is_match_with(
        "a",
        "a!(b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_should_match_a_a_b() {
    assert!(is_match_with(
        "a",
        "a?(a|b)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_should_match_a_x() {
    assert!(is_match_with(
        "a",
        "a?(x)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_should_not_match_a_b() {
    assert!(!is_match_with(
        "a",
        "a??b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_should_not_match_b_a_b() {
    assert!(!is_match_with(
        "a",
        "b?(a|b)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_match_a_b() {
    assert!(is_match_with(
        "a((((b",
        "a(*b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_not_match_a_b_3() {
    assert!(!is_match_with(
        "a((((b",
        "a(b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_not_match_a_b_4() {
    assert!(!is_match_with(
        "a((((b",
        "a\\(b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_match_a_b_2() {
    assert!(is_match_with(
        "a((b",
        "a(*b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_not_match_a_b_5() {
    assert!(!is_match_with(
        "a((b",
        "a(b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_not_match_a_b_6() {
    assert!(!is_match_with(
        "a((b",
        "a\\(b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_match_a_b_3() {
    assert!(is_match_with(
        "a(b",
        "a(*b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_match_a_b_4() {
    assert!(is_match_with(
        "a(b",
        "a(b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_match_a_b_5() {
    assert!(is_match_with(
        "a\\(b",
        "a\\(b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_match_a_b_6() {
    assert!(is_match_with(
        "a(b",
        "a\\(b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_should_match_a_b_c_2() {
    assert!(is_match_with(
        "a.",
        "!(*.a|*.b|*.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_should_match_a_b_c_3() {
    assert!(is_match_with(
        "a.",
        "*!(.a|.b|.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_should_match_a_4() {
    assert!(is_match_with(
        "a.",
        "*.!(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_should_match_a_b_c_4() {
    assert!(is_match_with(
        "a.",
        "*.!(a|b|c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_should_not_match_a_b_ab_a_b_c_d() {
    assert!(!is_match_with(
        "a.",
        "*.(a|b|@(ab|a*@(b))*(c)d)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_should_not_match_b_d() {
    assert!(!is_match_with(
        "a.",
        "*.+(b|d)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_a_should_not_match_a_b() {
    assert!(!is_match_with(
        "a.a",
        "!(*.[a-b]*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_a_should_not_match_a_b_c() {
    assert!(!is_match_with(
        "a.a",
        "!(*.a|*.b|*.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_a_should_not_match_a_b_a_b() {
    assert!(!is_match_with(
        "a.a",
        "!(*[a-b].[a-b]*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_a_should_not_match_a_b_2() {
    assert!(!is_match_with(
        "a.a",
        "!*.(a|b)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_a_should_not_match_a_b_3() {
    assert!(!is_match_with(
        "a.a",
        "!*.(a|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_a_should_match_a_d_a_b() {
    assert!(is_match_with(
        "a.a",
        "(a|d).(a|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_a_should_match_b_a_a() {
    assert!(is_match_with(
        "a.a",
        "(b|a).(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_a_should_match_a_b_c() {
    assert!(is_match_with(
        "a.a",
        "*!(.a|.b|.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_a_should_not_match_a() {
    assert!(!is_match_with(
        "a.a",
        "*.!(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_a_should_not_match_a_b_c_2() {
    assert!(!is_match_with(
        "a.a",
        "*.!(a|b|c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_a_should_match_a_b_ab_a_b_c_d() {
    assert!(is_match_with(
        "a.a",
        "*.(a|b|@(ab|a*@(b))*(c)d)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_a_should_not_match_b_d() {
    assert!(!is_match_with(
        "a.a",
        "*.+(b|d)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_a_should_match_b_a_a_2() {
    assert!(is_match_with(
        "a.a",
        "@(b|a).@(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_a_a_should_not_match_a_b() {
    assert!(!is_match_with(
        "a.a.a",
        "!(*.[a-b]*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_a_a_should_not_match_a_b_a_b() {
    assert!(!is_match_with(
        "a.a.a",
        "!(*[a-b].[a-b]*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_a_a_should_not_match_a_b_2() {
    assert!(!is_match_with(
        "a.a.a",
        "!*.(a|b)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_a_a_should_not_match_a_b_3() {
    assert!(!is_match_with(
        "a.a.a",
        "!*.(a|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_a_a_should_match_a() {
    assert!(is_match_with(
        "a.a.a",
        "*.!(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_a_a_should_not_match_b_d() {
    assert!(!is_match_with(
        "a.a.a",
        "*.+(b|d)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_aa_a_should_not_match_b_a_a() {
    assert!(!is_match_with(
        "a.aa.a",
        "(b|a).(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_aa_a_should_not_match_b_a_a_2() {
    assert!(!is_match_with(
        "a.aa.a",
        "@(b|a).@(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_abcd_should_match_a_b_c() {
    assert!(is_match_with(
        "a.abcd",
        "!(*.a|*.b|*.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_abcd_should_not_match_a_b_c() {
    assert!(!is_match_with(
        "a.abcd",
        "!(*.a|*.b|*.c)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_abcd_should_match_a_b_c_2() {
    assert!(is_match_with(
        "a.abcd",
        "*!(*.a|*.b|*.c)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_abcd_should_match_a_b_c_3() {
    assert!(is_match_with(
        "a.abcd",
        "*!(.a|.b|.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_abcd_should_match_a_b_c_4() {
    assert!(is_match_with(
        "a.abcd",
        "*.!(a|b|c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_abcd_should_not_match_a_b_c_2() {
    assert!(!is_match_with(
        "a.abcd",
        "*.!(a|b|c)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_abcd_should_match_a_b_ab_a_b_c_d() {
    assert!(is_match_with(
        "a.abcd",
        "*.(a|b|@(ab|a*@(b))*(c)d)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_not_match() {
    assert!(!is_match_with(
        "a.b",
        "!(*.*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_not_match_a_b_7() {
    assert!(!is_match_with(
        "a.b",
        "!(*.[a-b]*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_not_match_a_b_c() {
    assert!(!is_match_with(
        "a.b",
        "!(*.a|*.b|*.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_not_match_a_b_a_b() {
    assert!(!is_match_with(
        "a.b",
        "!(*[a-b].[a-b]*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_not_match_a_b_8() {
    assert!(!is_match_with(
        "a.b",
        "!*.(a|b)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_not_match_a_b_9() {
    assert!(!is_match_with(
        "a.b",
        "!*.(a|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_match_a_d_a_b() {
    assert!(is_match_with(
        "a.b",
        "(a|d).(a|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_match_a_b_c() {
    assert!(is_match_with(
        "a.b",
        "*!(.a|.b|.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_match_a() {
    assert!(is_match_with(
        "a.b",
        "*.!(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_not_match_a_b_c_2() {
    assert!(!is_match_with(
        "a.b",
        "*.!(a|b|c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_match_a_b_ab_a_b_c_d() {
    assert!(is_match_with(
        "a.b",
        "*.(a|b|@(ab|a*@(b))*(c)d)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_match_b_d() {
    assert!(is_match_with(
        "a.b",
        "*.+(b|d)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_bb_should_not_match_a_b() {
    assert!(!is_match_with(
        "a.bb",
        "!(*.[a-b]*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_bb_should_not_match_a_b_a_b() {
    assert!(!is_match_with(
        "a.bb",
        "!(*[a-b].[a-b]*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_bb_should_match_a_b() {
    assert!(is_match_with(
        "a.bb",
        "!*.(a|b)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_bb_should_not_match_a_b_2() {
    assert!(!is_match_with(
        "a.bb",
        "!*.(a|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_bb_should_not_match_a_b_3() {
    assert!(!is_match_with(
        "a.bb",
        "!*.*(a|b)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_bb_should_match_a_d_a_b() {
    assert!(is_match_with(
        "a.bb",
        "(a|d).(a|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_bb_should_not_match_b_a_a() {
    assert!(!is_match_with(
        "a.bb",
        "(b|a).(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_bb_should_match_b_d() {
    assert!(is_match_with(
        "a.bb",
        "*.+(b|d)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_bb_should_not_match_b_a_a_2() {
    assert!(!is_match_with(
        "a.bb",
        "@(b|a).@(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_c_should_not_match_a_b_c() {
    assert!(!is_match_with(
        "a.c",
        "!(*.a|*.b|*.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_c_should_match_a_b_c() {
    assert!(is_match_with(
        "a.c",
        "*!(.a|.b|.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_c_should_not_match_a_b_c_2() {
    assert!(!is_match_with(
        "a.c",
        "*.!(a|b|c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_c_should_not_match_a_b_ab_a_b_c_d() {
    assert!(!is_match_with(
        "a.c",
        "*.(a|b|@(ab|a*@(b))*(c)d)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_c_d_should_match_a_b_c() {
    assert!(is_match_with(
        "a.c.d",
        "!(*.a|*.b|*.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_c_d_should_match_a_b_c_2() {
    assert!(is_match_with(
        "a.c.d",
        "*!(.a|.b|.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_c_d_should_match_a_b_c_3() {
    assert!(is_match_with(
        "a.c.d",
        "*.!(a|b|c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_c_d_should_not_match_a_b_ab_a_b_c_d() {
    assert!(!is_match_with(
        "a.c.d",
        "*.(a|b|@(ab|a*@(b))*(c)d)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_ccc_should_match_a_b() {
    assert!(is_match_with(
        "a.ccc",
        "!(*.[a-b]*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_ccc_should_match_a_b_a_b() {
    assert!(is_match_with(
        "a.ccc",
        "!(*[a-b].[a-b]*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_ccc_should_match_a_b_2() {
    assert!(is_match_with(
        "a.ccc",
        "!*.(a|b)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_ccc_should_match_a_b_3() {
    assert!(is_match_with(
        "a.ccc",
        "!*.(a|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_ccc_should_not_match_b_d() {
    assert!(!is_match_with(
        "a.ccc",
        "*.+(b|d)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_js_should_not_match_js() {
    assert!(!is_match_with(
        "a.js",
        "!(*.js)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_js_should_match_js() {
    assert!(is_match_with(
        "a.js",
        "*!(.js)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_js_should_not_match_js_2() {
    assert!(!is_match_with(
        "a.js",
        "*.!(js)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_js_should_not_match_a_js() {
    assert!(!is_match_with(
        "a.js",
        "a.!(js)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_js_should_not_match_a_js_2() {
    assert!(!is_match_with(
        "a.js",
        "a.!(js)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_js_js_should_not_match_js() {
    assert!(!is_match_with(
        "a.js.js",
        "!(*.js)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_js_js_should_match_js() {
    assert!(is_match_with(
        "a.js.js",
        "*!(.js)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_js_js_should_match_js_2() {
    assert!(is_match_with(
        "a.js.js",
        "*.!(js)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_js_js_should_match_js_js() {
    assert!(is_match_with(
        "a.js.js",
        "*.*(js).js",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_md_should_match_js() {
    assert!(is_match_with(
        "a.md",
        "!(*.js)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_md_should_match_js_2() {
    assert!(is_match_with(
        "a.md",
        "*!(.js)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_md_should_match_js_3() {
    assert!(is_match_with(
        "a.md",
        "*.!(js)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_md_should_match_a_js() {
    assert!(is_match_with(
        "a.md",
        "a.!(js)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_md_should_match_a_js_2() {
    assert!(is_match_with(
        "a.md",
        "a.!(js)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_md_js_should_not_match_js_js() {
    assert!(!is_match_with(
        "a.md.js",
        "*.*(js).js",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_txt_should_match_a_js() {
    assert!(is_match_with(
        "a.txt",
        "a.!(js)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_txt_should_match_a_js_2() {
    assert!(is_match_with(
        "a.txt",
        "a.!(js)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_z_should_match_a_z() {
    assert!(is_match_with(
        "a/!(z)",
        "a/!(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_match_a_z() {
    assert!(is_match_with(
        "a/b",
        "a/!(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_c_txt_should_not_match_b_txt() {
    assert!(!is_match_with(
        "a/b/c.txt",
        "*/b/!(*).txt",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_c_txt_should_not_match_b_c_txt() {
    assert!(!is_match_with(
        "a/b/c.txt",
        "*/b/!(c).txt",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_c_txt_should_match_b_cc_txt() {
    assert!(is_match_with(
        "a/b/c.txt",
        "*/b/!(cc).txt",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_cc_txt_should_not_match_b_txt() {
    assert!(!is_match_with(
        "a/b/cc.txt",
        "*/b/!(*).txt",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_cc_txt_should_not_match_b_c_txt() {
    assert!(!is_match_with(
        "a/b/cc.txt",
        "*/b/!(c).txt",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_cc_txt_should_not_match_b_cc_txt() {
    assert!(!is_match_with(
        "a/b/cc.txt",
        "*/b/!(cc).txt",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_dir_foo_txt_should_match_dir_bar_txt() {
    assert!(is_match_with(
        "a/dir/foo.txt",
        "*/dir/**/!(bar).txt",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_z_should_not_match_a_z() {
    assert!(!is_match_with(
        "a/z",
        "a/!(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_not_match_a_b_10() {
    assert!(!is_match_with(
        "a\\(b",
        "a(*b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_not_match_a_b_11() {
    assert!(!is_match_with(
        "a\\(b",
        "a(b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_z_should_match_a_z_2() {
    assert!(is_match_with(
        "a\\\\z",
        "a\\\\z",
        r#"{"bash":true,"windows":false}"#
    ));
}

#[test]
fn a_z_should_match_a_z_3() {
    assert!(is_match_with(
        "a\\\\z",
        "a\\\\z",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_b_should_match_a_b_7() {
    assert!(is_match_with("a\\b", "a/b", r#"{"windows":true}"#));
}

#[test]
fn a_z_should_match_a_z_4() {
    assert!(is_match_with(
        "a\\\\z",
        "a\\\\z",
        r#"{"bash":true,"windows":true}"#
    ));
    assert!(is_match_with(
        "a\\z",
        "a\\z",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn a_z_should_not_match_a_z_2() {
    assert!(is_match_with(
        "a\\z",
        "a\\z",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aa_should_not_match_a_b() {
    assert!(!is_match_with(
        "aa",
        "!(a!(b))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aa_should_match_a() {
    assert!(is_match_with(
        "aa",
        "!(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aa_should_not_match_a() {
    assert!(!is_match_with(
        "aa",
        "!(a)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aa_should_not_match() {
    assert!(!is_match_with("aa", "?", r#"{"bash":true,"windows":true}"#));
}

#[test]
fn aa_should_not_match_a_b_2() {
    assert!(!is_match_with(
        "aa",
        "@(a)b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aa_should_match_a_b() {
    assert!(is_match_with(
        "aa",
        "a!(b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aa_should_not_match_a_b_3() {
    assert!(!is_match_with(
        "aa",
        "a??b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aa_aa_should_not_match_b_a_a() {
    assert!(!is_match_with(
        "aa.aa",
        "(b|a).(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aa_aa_should_not_match_b_a_a_2() {
    assert!(!is_match_with(
        "aa.aa",
        "@(b|a).@(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aaa_should_not_match_a() {
    assert!(!is_match_with(
        "aaa",
        "!(a)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aaa_should_match_a_b() {
    assert!(is_match_with(
        "aaa",
        "a!(b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aaaaaaabababab_should_match_ab() {
    assert!(is_match_with(
        "aaaaaaabababab",
        "*ab",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aaac_should_match_a_a_c() {
    assert!(is_match_with(
        "aaac",
        "*(@(a))a@(c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aaaz_should_match_a_z() {
    assert!(is_match_with(
        "aaaz",
        "[a*(]*z",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aab_should_not_match_a() {
    assert!(!is_match_with(
        "aab",
        "!(a)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aab_should_not_match() {
    assert!(!is_match_with(
        "aab",
        "?",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aab_should_not_match_2() {
    assert!(!is_match_with(
        "aab",
        "??",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aab_should_not_match_c_b() {
    assert!(!is_match_with(
        "aab",
        "@(c)b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aab_should_match_a_b() {
    assert!(is_match_with(
        "aab",
        "a!(b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aab_should_not_match_a_b() {
    assert!(!is_match_with(
        "aab",
        "a??b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aac_should_match_a_a_c() {
    assert!(is_match_with(
        "aac",
        "*(@(a))a@(c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aac_should_not_match_a_b_c() {
    assert!(!is_match_with(
        "aac",
        "*(@(a))b@(c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aax_should_not_match_a_a_b() {
    assert!(!is_match_with(
        "aax",
        "a!(a*|b)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aax_should_match_a_x_b() {
    assert!(is_match_with(
        "aax",
        "a!(x*|b)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aax_should_match_a_a_b() {
    assert!(is_match_with(
        "aax",
        "a?(a*|b)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn aaz_should_match_a_z() {
    assert!(is_match_with(
        "aaz",
        "[a*(]*z",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_match() {
    assert!(is_match_with(
        "ab",
        "!(*.*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_match_a_b() {
    assert!(is_match_with(
        "ab",
        "!(a!(b))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_not_match_a() {
    assert!(!is_match_with(
        "ab",
        "!(a)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_match_a_b_2() {
    assert!(is_match_with(
        "ab",
        "@(a+|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_match_a_b_3() {
    assert!(is_match_with(
        "ab",
        "(a+|b)+",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_not_match_a_bc() {
    assert!(!is_match_with(
        "ab",
        "*?(a)bc",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_not_match_a_b_b() {
    assert!(!is_match_with(
        "ab",
        "a!(*(b|B))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_not_match_a_b_b_2() {
    assert!(!is_match_with(
        "ab",
        "a!(@(b|B))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_not_match_a_b_b_3() {
    assert!(!is_match_with(
        "aB",
        "a!(@(b|B))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_not_match_a_b() {
    assert!(!is_match_with(
        "ab",
        "a!(b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_not_match_a_b_2() {
    assert!(!is_match_with(
        "ab",
        "a(*b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_not_match_a_b_3() {
    assert!(!is_match_with(
        "ab",
        "a(b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_not_match_a_b_foo_bar_d() {
    assert!(!is_match_with(
        "ab",
        "a(b*(foo|bar))d",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_not_match_a_b_4() {
    assert!(!is_match_with("ab", "a/b", r#"{"windows":true}"#));
}

#[test]
fn ab_should_not_match_a_b_5() {
    assert!(!is_match_with(
        "ab",
        "a\\(b",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_match_ab_e_f() {
    assert!(is_match_with(
        "ab",
        "ab*(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_match_ab() {
    assert!(is_match_with(
        "ab",
        "ab**",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_match_ab_e_f_2() {
    assert!(is_match_with(
        "ab",
        "ab**(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_not_match_ab_e_f_g() {
    assert!(!is_match_with(
        "ab",
        "ab**(e|f)g",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_not_match_ab_ef() {
    assert!(!is_match_with(
        "ab",
        "ab***ef",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_not_match_ab_e_f() {
    assert!(!is_match_with(
        "ab",
        "ab*+(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_not_match_ab_d_e_f() {
    assert!(!is_match_with(
        "ab",
        "ab*d+(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_not_match_ab_e_f_2() {
    assert!(!is_match_with(
        "ab",
        "ab?*(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_cxd_efxg_hi_should_match_x_i() {
    assert!(is_match_with(
        "ab/cXd/efXg/hi",
        "**/*X*/**/*i",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_cxd_efxg_hi_should_match_x_i_2() {
    assert!(is_match_with(
        "ab/cXd/efXg/hi",
        "*/*X*/*/*i",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_cxd_efxg_hi_should_match_x_i_3() {
    assert!(is_match_with(
        "ab/cXd/efXg/hi",
        "*X*i",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_cxd_efxg_hi_should_match_xg_i() {
    assert!(is_match_with(
        "ab/cXd/efXg/hi",
        "*Xg*i",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ab_should_match_a_b_b() {
    assert!(is_match_with(
        "ab]",
        "a!(@(b|B))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abab_should_match_a_b() {
    assert!(is_match_with(
        "abab",
        "(a+|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abab_should_match_a_b_2() {
    assert!(is_match_with(
        "abab",
        "(a+|b)+",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abab_should_not_match_a_bc() {
    assert!(!is_match_with(
        "abab",
        "*?(a)bc",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abab_should_not_match_a_b_foo_bar_d() {
    assert!(!is_match_with(
        "abab",
        "a(b*(foo|bar))d",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abab_should_not_match_ab_e_f() {
    assert!(!is_match_with(
        "abab",
        "ab*(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abab_should_match_ab() {
    assert!(is_match_with(
        "abab",
        "ab**",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abab_should_match_ab_e_f() {
    assert!(is_match_with(
        "abab",
        "ab**(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abab_should_not_match_ab_e_f_g() {
    assert!(!is_match_with(
        "abab",
        "ab**(e|f)g",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abab_should_not_match_ab_ef() {
    assert!(!is_match_with(
        "abab",
        "ab***ef",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abab_should_not_match_ab_e_f_2() {
    assert!(!is_match_with(
        "abab",
        "ab*+(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abab_should_not_match_ab_d_e_f() {
    assert!(!is_match_with(
        "abab",
        "ab*d+(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abab_should_not_match_ab_e_f_3() {
    assert!(!is_match_with(
        "abab",
        "ab?*(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abb_should_match() {
    assert!(is_match_with(
        "abb",
        "!(*.*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abb_should_not_match_a() {
    assert!(!is_match_with(
        "abb",
        "!(a)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abb_should_not_match_a_b() {
    assert!(!is_match_with(
        "abb",
        "a!(b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abbcd_should_match_ab_a_b_c_d() {
    assert!(is_match_with(
        "abbcd",
        "@(ab|a*(b))*(c)d",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abc_should_not_match_a_b_c() {
    assert!(!is_match_with(
        "abc",
        "\\a\\b\\c",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abc_should_match_a_b_b() {
    assert!(is_match_with(
        "aBc",
        "a!(@(b|B))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcd_should_match_a_b_c_d() {
    assert!(is_match_with(
        "abcd",
        "?@(a|b)*@(c)d",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcd_should_match_ab_a_b_c_d() {
    assert!(is_match_with(
        "abcd",
        "@(ab|a*@(b))*(c)d",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcd_abcdefg_abcdefghijk_abcdefghijklmnop_txt_should_match_a_b_g_n_t() {
    assert!(is_match_with(
        "abcd/abcdefg/abcdefghijk/abcdefghijklmnop.txt",
        "**/*a*b*g*n*t",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcd_abcdefg_abcdefghijk_abcdefghijklmnop_txtz_should_not_match_a_b_g() {
    assert!(!is_match_with(
        "abcd/abcdefg/abcdefghijk/abcdefghijklmnop.txtz",
        "**/*a*b*g*n*t",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcdef_should_match_a_b() {
    assert!(is_match_with(
        "abcdef",
        "(a+|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcdef_should_not_match_a_b() {
    assert!(!is_match_with(
        "abcdef",
        "(a+|b)+",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcdef_should_not_match_a_bc() {
    assert!(!is_match_with(
        "abcdef",
        "*?(a)bc",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcdef_should_not_match_a_b_foo_bar_d() {
    assert!(!is_match_with(
        "abcdef",
        "a(b*(foo|bar))d",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcdef_should_not_match_ab_e_f() {
    assert!(!is_match_with(
        "abcdef",
        "ab*(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcdef_should_match_ab() {
    assert!(is_match_with(
        "abcdef",
        "ab**",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcdef_should_match_ab_e_f() {
    assert!(is_match_with(
        "abcdef",
        "ab**(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcdef_should_not_match_ab_e_f_g() {
    assert!(!is_match_with(
        "abcdef",
        "ab**(e|f)g",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcdef_should_match_ab_ef() {
    assert!(is_match_with(
        "abcdef",
        "ab***ef",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcdef_should_match_ab_e_f_2() {
    assert!(is_match_with(
        "abcdef",
        "ab*+(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcdef_should_match_ab_d_e_f() {
    assert!(is_match_with(
        "abcdef",
        "ab*d+(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcdef_should_not_match_ab_e_f_2() {
    assert!(!is_match_with(
        "abcdef",
        "ab?*(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfef_should_match_a_b() {
    assert!(is_match_with(
        "abcfef",
        "(a+|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfef_should_not_match_a_b() {
    assert!(!is_match_with(
        "abcfef",
        "(a+|b)+",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfef_should_not_match_a_bc() {
    assert!(!is_match_with(
        "abcfef",
        "*?(a)bc",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfef_should_not_match_a_b_foo_bar_d() {
    assert!(!is_match_with(
        "abcfef",
        "a(b*(foo|bar))d",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfef_should_not_match_ab_e_f() {
    assert!(!is_match_with(
        "abcfef",
        "ab*(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfef_should_match_ab() {
    assert!(is_match_with(
        "abcfef",
        "ab**",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfef_should_match_ab_e_f() {
    assert!(is_match_with(
        "abcfef",
        "ab**(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfef_should_not_match_ab_e_f_g() {
    assert!(!is_match_with(
        "abcfef",
        "ab**(e|f)g",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfef_should_match_ab_ef() {
    assert!(is_match_with(
        "abcfef",
        "ab***ef",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfef_should_match_ab_e_f_2() {
    assert!(is_match_with(
        "abcfef",
        "ab*+(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfef_should_not_match_ab_d_e_f() {
    assert!(!is_match_with(
        "abcfef",
        "ab*d+(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfef_should_match_ab_e_f_3() {
    assert!(is_match_with(
        "abcfef",
        "ab?*(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfefg_should_match_a_b() {
    assert!(is_match_with(
        "abcfefg",
        "(a+|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfefg_should_not_match_a_b() {
    assert!(!is_match_with(
        "abcfefg",
        "(a+|b)+",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfefg_should_not_match_a_bc() {
    assert!(!is_match_with(
        "abcfefg",
        "*?(a)bc",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfefg_should_not_match_a_b_foo_bar_d() {
    assert!(!is_match_with(
        "abcfefg",
        "a(b*(foo|bar))d",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfefg_should_not_match_ab_e_f() {
    assert!(!is_match_with(
        "abcfefg",
        "ab*(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfefg_should_match_ab() {
    assert!(is_match_with(
        "abcfefg",
        "ab**",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfefg_should_match_ab_e_f() {
    assert!(is_match_with(
        "abcfefg",
        "ab**(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfefg_should_match_ab_e_f_g() {
    assert!(is_match_with(
        "abcfefg",
        "ab**(e|f)g",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfefg_should_not_match_ab_ef() {
    assert!(!is_match_with(
        "abcfefg",
        "ab***ef",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfefg_should_not_match_ab_e_f_2() {
    assert!(!is_match_with(
        "abcfefg",
        "ab*+(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfefg_should_not_match_ab_d_e_f() {
    assert!(!is_match_with(
        "abcfefg",
        "ab*d+(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcfefg_should_not_match_ab_e_f_3() {
    assert!(!is_match_with(
        "abcfefg",
        "ab?*(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcx_should_match() {
    assert!(is_match_with(
        "abcx",
        "!([[*])*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcx_should_match_a_b() {
    assert!(is_match_with(
        "abcx",
        "+(a|b\\[)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcx_should_not_match_a_z() {
    assert!(!is_match_with(
        "abcx",
        "[a*(]*z",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcxdefxghi_should_match_x_i() {
    assert!(is_match_with(
        "abcXdefXghi",
        "*X*i",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcz_should_match() {
    assert!(is_match_with(
        "abcz",
        "!([[*])*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcz_should_match_a_b() {
    assert!(is_match_with(
        "abcz",
        "+(a|b\\[)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abcz_should_match_a_z() {
    assert!(is_match_with(
        "abcz",
        "[a*(]*z",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abd_should_match_a_b() {
    assert!(is_match_with(
        "abd",
        "(a+|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abd_should_not_match_a_b() {
    assert!(!is_match_with(
        "abd",
        "(a+|b)+",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abd_should_not_match_a_bc() {
    assert!(!is_match_with(
        "abd",
        "*?(a)bc",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abd_should_match_a_b_b() {
    assert!(is_match_with(
        "abd",
        "a!(*(b|B))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abd_should_match_a_b_b_2() {
    assert!(is_match_with(
        "abd",
        "a!(@(b|B))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abd_should_not_match_a_b_b_d() {
    assert!(!is_match_with(
        "abd",
        "a!(@(b|B))d",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abd_should_match_a_b_foo_bar_d() {
    assert!(is_match_with(
        "abd",
        "a(b*(foo|bar))d",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abd_should_match_a_b_c_d() {
    assert!(is_match_with(
        "abd",
        "a+(b|c)d",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abd_should_match_a_b_foo_bar_d_2() {
    assert!(is_match_with(
        "abd",
        "a[b*(foo|bar)]d",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abd_should_not_match_ab_e_f() {
    assert!(!is_match_with(
        "abd",
        "ab*(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abd_should_match_ab() {
    assert!(is_match_with(
        "abd",
        "ab**",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abd_should_match_ab_e_f() {
    assert!(is_match_with(
        "abd",
        "ab**(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abd_should_not_match_ab_e_f_g() {
    assert!(!is_match_with(
        "abd",
        "ab**(e|f)g",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abd_should_not_match_ab_ef() {
    assert!(!is_match_with(
        "abd",
        "ab***ef",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abd_should_not_match_ab_e_f_2() {
    assert!(!is_match_with(
        "abd",
        "ab*+(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abd_should_not_match_ab_d_e_f() {
    assert!(!is_match_with(
        "abd",
        "ab*d+(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abd_should_match_ab_e_f_2() {
    assert!(is_match_with(
        "abd",
        "ab?*(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abef_should_match_a_b() {
    assert!(is_match_with(
        "abef",
        "(a+|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abef_should_not_match_a_b() {
    assert!(!is_match_with(
        "abef",
        "(a+|b)+",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abef_should_not_match_a_b_2() {
    assert!(!is_match_with(
        "abef",
        "*(a+|b)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abef_should_not_match_a_bc() {
    assert!(!is_match_with(
        "abef",
        "*?(a)bc",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abef_should_not_match_a_b_foo_bar_d() {
    assert!(!is_match_with(
        "abef",
        "a(b*(foo|bar))d",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abef_should_match_ab_e_f() {
    assert!(is_match_with(
        "abef",
        "ab*(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abef_should_match_ab() {
    assert!(is_match_with(
        "abef",
        "ab**",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abef_should_match_ab_e_f_2() {
    assert!(is_match_with(
        "abef",
        "ab**(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abef_should_not_match_ab_e_f_g() {
    assert!(!is_match_with(
        "abef",
        "ab**(e|f)g",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abef_should_match_ab_ef() {
    assert!(is_match_with(
        "abef",
        "ab***ef",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abef_should_match_ab_e_f_3() {
    assert!(is_match_with(
        "abef",
        "ab*+(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abef_should_not_match_ab_d_e_f() {
    assert!(!is_match_with(
        "abef",
        "ab*d+(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abef_should_match_ab_e_f_4() {
    assert!(is_match_with(
        "abef",
        "ab?*(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abz_should_not_match_a() {
    assert!(!is_match_with(
        "abz",
        "a!(*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abz_should_match_a_z() {
    assert!(is_match_with(
        "abz",
        "a!(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abz_should_match_a_z_2() {
    assert!(is_match_with(
        "abz",
        "a*!(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abz_should_not_match_a_z() {
    assert!(!is_match_with(
        "abz",
        "a*(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abz_should_match_a_z_3() {
    assert!(is_match_with(
        "abz",
        "a**(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abz_should_match_a_z_4() {
    assert!(is_match_with(
        "abz",
        "a*@(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abz_should_not_match_a_z_2() {
    assert!(!is_match_with(
        "abz",
        "a+(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abz_should_not_match_a_z_3() {
    assert!(!is_match_with(
        "abz",
        "a?(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn abz_should_not_match_a_z_4() {
    assert!(!is_match_with(
        "abz",
        "a@(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ac_should_not_match_a() {
    assert!(!is_match_with(
        "ac",
        "!(a)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ac_should_match_a_a_c() {
    assert!(is_match_with(
        "ac",
        "*(@(a))a@(c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ac_should_match_a_b_b() {
    assert!(is_match_with(
        "ac",
        "a!(*(b|B))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ac_should_match_a_b_b_2() {
    assert!(is_match_with(
        "ac",
        "a!(@(b|B))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ac_should_match_a_b() {
    assert!(is_match_with(
        "ac",
        "a!(b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn accdef_should_match_a_b() {
    assert!(is_match_with(
        "accdef",
        "(a+|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn accdef_should_not_match_a_b() {
    assert!(!is_match_with(
        "accdef",
        "(a+|b)+",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn accdef_should_not_match_a_bc() {
    assert!(!is_match_with(
        "accdef",
        "*?(a)bc",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn accdef_should_not_match_a_b_foo_bar_d() {
    assert!(!is_match_with(
        "accdef",
        "a(b*(foo|bar))d",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn accdef_should_not_match_ab_e_f() {
    assert!(!is_match_with(
        "accdef",
        "ab*(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn accdef_should_not_match_ab() {
    assert!(!is_match_with(
        "accdef",
        "ab**",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn accdef_should_not_match_ab_e_f_2() {
    assert!(!is_match_with(
        "accdef",
        "ab**(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn accdef_should_not_match_ab_e_f_g() {
    assert!(!is_match_with(
        "accdef",
        "ab**(e|f)g",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn accdef_should_not_match_ab_ef() {
    assert!(!is_match_with(
        "accdef",
        "ab***ef",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn accdef_should_not_match_ab_e_f_3() {
    assert!(!is_match_with(
        "accdef",
        "ab*+(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn accdef_should_not_match_ab_d_e_f() {
    assert!(!is_match_with(
        "accdef",
        "ab*d+(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn accdef_should_not_match_ab_e_f_4() {
    assert!(!is_match_with(
        "accdef",
        "ab?*(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn acd_should_match_a_b() {
    assert!(is_match_with(
        "acd",
        "(a+|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn acd_should_not_match_a_b() {
    assert!(!is_match_with(
        "acd",
        "(a+|b)+",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn acd_should_not_match_a_bc() {
    assert!(!is_match_with(
        "acd",
        "*?(a)bc",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn acd_should_match_ab_a_b_c_d() {
    assert!(is_match_with(
        "acd",
        "@(ab|a*(b))*(c)d",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn acd_should_match_a_b_b() {
    assert!(is_match_with(
        "acd",
        "a!(*(b|B))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn acd_should_match_a_b_b_2() {
    assert!(is_match_with(
        "acd",
        "a!(@(b|B))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn acd_should_match_a_b_b_d() {
    assert!(is_match_with(
        "acd",
        "a!(@(b|B))d",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn acd_should_not_match_a_b_foo_bar_d() {
    assert!(!is_match_with(
        "acd",
        "a(b*(foo|bar))d",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn acd_should_match_a_b_c_d() {
    assert!(is_match_with(
        "acd",
        "a+(b|c)d",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn acd_should_not_match_a_b_foo_bar_d_2() {
    assert!(!is_match_with(
        "acd",
        "a[b*(foo|bar)]d",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn acd_should_not_match_ab_e_f() {
    assert!(!is_match_with(
        "acd",
        "ab*(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn acd_should_not_match_ab() {
    assert!(!is_match_with(
        "acd",
        "ab**",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn acd_should_not_match_ab_e_f_2() {
    assert!(!is_match_with(
        "acd",
        "ab**(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn acd_should_not_match_ab_e_f_g() {
    assert!(!is_match_with(
        "acd",
        "ab**(e|f)g",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn acd_should_not_match_ab_ef() {
    assert!(!is_match_with(
        "acd",
        "ab***ef",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn acd_should_not_match_ab_e_f_3() {
    assert!(!is_match_with(
        "acd",
        "ab*+(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn acd_should_not_match_ab_d_e_f() {
    assert!(!is_match_with(
        "acd",
        "ab*d+(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn acd_should_not_match_ab_e_f_4() {
    assert!(!is_match_with(
        "acd",
        "ab?*(e|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ax_should_match_a_b() {
    assert!(is_match_with(
        "ax",
        "?(a*|b)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ax_should_not_match_a_b() {
    assert!(!is_match_with(
        "ax",
        "a?(b*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn axz_should_not_match_a_z() {
    assert!(!is_match_with(
        "axz",
        "a+(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn az_should_not_match_a() {
    assert!(!is_match_with(
        "az",
        "a!(*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn az_should_not_match_a_z() {
    assert!(!is_match_with(
        "az",
        "a!(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn az_should_match_a_z() {
    assert!(is_match_with(
        "az",
        "a*!(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn az_should_match_a_z_2() {
    assert!(is_match_with(
        "az",
        "a*(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn az_should_match_a_z_3() {
    assert!(is_match_with(
        "az",
        "a**(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn az_should_match_a_z_4() {
    assert!(is_match_with(
        "az",
        "a*@(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn az_should_match_a_z_5() {
    assert!(is_match_with(
        "az",
        "a+(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn az_should_match_a_z_6() {
    assert!(is_match_with(
        "az",
        "a?(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn az_should_match_a_z_7() {
    assert!(is_match_with(
        "az",
        "a@(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn az_should_not_match_a_z_2() {
    assert!(!is_match_with(
        "az",
        "a\\\\z",
        r#"{"bash":true,"windows":false}"#
    ));
}

#[test]
fn az_should_not_match_a_z_3() {
    assert!(!is_match_with(
        "az",
        "a\\\\z",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn b_should_match_a() {
    assert!(is_match_with(
        "b",
        "!(a)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn b_should_match_a_b() {
    assert!(is_match_with(
        "b",
        "(a+|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn b_should_not_match_a_b() {
    assert!(!is_match_with(
        "b",
        "a!(b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn b_a_should_match_b_a_a() {
    assert!(is_match_with(
        "b.a",
        "(b|a).(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn b_a_should_match_b_a_a_2() {
    assert!(is_match_with(
        "b.a",
        "@(b|a).@(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn b_a_should_not_match_b_a() {
    assert!(!is_match_with(
        "b/a",
        "!(b/a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn b_b_should_match_b_a() {
    assert!(is_match_with(
        "b/b",
        "!(b/a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn b_c_should_match_b_a() {
    assert!(is_match_with(
        "b/c",
        "!(b/a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn b_c_should_not_match_b_c() {
    assert!(!is_match_with(
        "b/c",
        "b/!(c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn b_c_should_match_b_cc() {
    assert!(is_match_with(
        "b/c",
        "b/!(cc)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn b_c_txt_should_not_match_b_c_txt() {
    assert!(!is_match_with(
        "b/c.txt",
        "b/!(c).txt",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn b_c_txt_should_match_b_cc_txt() {
    assert!(is_match_with(
        "b/c.txt",
        "b/!(cc).txt",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn b_cc_should_match_b_c() {
    assert!(is_match_with(
        "b/cc",
        "b/!(c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn b_cc_should_not_match_b_cc() {
    assert!(!is_match_with(
        "b/cc",
        "b/!(cc)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn b_cc_txt_should_not_match_b_c_txt() {
    assert!(!is_match_with(
        "b/cc.txt",
        "b/!(c).txt",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn b_cc_txt_should_not_match_b_cc_txt() {
    assert!(!is_match_with(
        "b/cc.txt",
        "b/!(cc).txt",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn b_ccc_should_match_b_c() {
    assert!(is_match_with(
        "b/ccc",
        "b/!(c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ba_should_match_a_b() {
    assert!(is_match_with(
        "ba",
        "!(a!(b))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ba_should_match_b_a_b() {
    assert!(is_match_with(
        "ba",
        "b?(a|b)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn baaac_should_not_match_a_a_c() {
    assert!(!is_match_with(
        "baaac",
        "*(@(a))a@(c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn bar_should_match_foo() {
    assert!(is_match_with(
        "bar",
        "!(foo)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn bar_should_match_foo_2() {
    assert!(is_match_with(
        "bar",
        "!(foo)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn bar_should_match_foo_b() {
    assert!(is_match_with(
        "bar",
        "!(foo)b*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn bar_should_match_foo_3() {
    assert!(is_match_with(
        "bar",
        "*(!(foo))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn baz_should_match_foo() {
    assert!(is_match_with(
        "baz",
        "!(foo)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn baz_should_match_foo_b() {
    assert!(is_match_with(
        "baz",
        "!(foo)b*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn baz_should_match_foo_2() {
    assert!(is_match_with(
        "baz",
        "*(!(foo))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn bb_should_match_a_b() {
    assert!(is_match_with(
        "bb",
        "!(a!(b))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn bb_should_match_a() {
    assert!(is_match_with(
        "bb",
        "!(a)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn bb_should_not_match_a_b() {
    assert!(!is_match_with(
        "bb",
        "a!(b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn bb_should_not_match_a_a_b() {
    assert!(!is_match_with(
        "bb",
        "a?(a|b)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn bbc_should_match() {
    assert!(is_match_with(
        "bbc",
        "!([[*])*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn bbc_should_not_match_a_b() {
    assert!(!is_match_with(
        "bbc",
        "+(a|b\\[)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn bbc_should_not_match_a_z() {
    assert!(!is_match_with(
        "bbc",
        "[a*(]*z",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn bz_should_not_match_a_z() {
    assert!(!is_match_with(
        "bz",
        "a+(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_should_not_match_a_a_c() {
    assert!(!is_match_with(
        "c",
        "*(@(a))a@(c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_a_should_not_match_a_b() {
    assert!(!is_match_with(
        "c.a",
        "!(*.[a-b]*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_a_should_match_a_b_a_b() {
    assert!(is_match_with(
        "c.a",
        "!(*[a-b].[a-b]*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_a_should_not_match_a_b_2() {
    assert!(!is_match_with(
        "c.a",
        "!*.(a|b)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_a_should_not_match_a_b_3() {
    assert!(!is_match_with(
        "c.a",
        "!*.(a|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_a_should_not_match_b_a_a() {
    assert!(!is_match_with(
        "c.a",
        "(b|a).(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_a_should_not_match_a() {
    assert!(!is_match_with(
        "c.a",
        "*.!(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_a_should_not_match_b_d() {
    assert!(!is_match_with(
        "c.a",
        "*.+(b|d)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_a_should_not_match_b_a_a_2() {
    assert!(!is_match_with(
        "c.a",
        "@(b|a).@(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_c_should_not_match_a_b_c() {
    assert!(!is_match_with(
        "c.c",
        "!(*.a|*.b|*.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_c_should_match_a_b_c() {
    assert!(is_match_with(
        "c.c",
        "*!(.a|.b|.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_c_should_not_match_a_b_c_2() {
    assert!(!is_match_with(
        "c.c",
        "*.!(a|b|c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_c_should_not_match_a_b_ab_a_b_c_d() {
    assert!(!is_match_with(
        "c.c",
        "*.(a|b|@(ab|a*@(b))*(c)d)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_ccc_should_match_a_b() {
    assert!(is_match_with(
        "c.ccc",
        "!(*.[a-b]*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_ccc_should_match_a_b_a_b() {
    assert!(is_match_with(
        "c.ccc",
        "!(*[a-b].[a-b]*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_js_should_not_match_js() {
    assert!(!is_match_with(
        "c.js",
        "!(*.js)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_js_should_match_js() {
    assert!(is_match_with(
        "c.js",
        "*!(.js)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_js_should_not_match_js_2() {
    assert!(!is_match_with(
        "c.js",
        "*.!(js)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_a_v_should_match_c_z_v() {
    assert!(is_match_with(
        "c/a/v",
        "c/!(z)/v",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_a_v_should_not_match_c_z_v() {
    assert!(!is_match_with(
        "c/a/v",
        "c/*(z)/v",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_a_v_should_not_match_c_z_v_2() {
    assert!(!is_match_with(
        "c/a/v",
        "c/+(z)/v",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_a_v_should_not_match_c_z_v_3() {
    assert!(!is_match_with(
        "c/a/v",
        "c/@(z)/v",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_z_v_should_not_match_z() {
    assert!(!is_match_with(
        "c/z/v",
        "*(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_z_v_should_not_match_z_2() {
    assert!(!is_match_with(
        "c/z/v",
        "+(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_z_v_should_not_match_z_3() {
    assert!(!is_match_with(
        "c/z/v",
        "?(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_z_v_should_not_match_c_z_v() {
    assert!(!is_match_with(
        "c/z/v",
        "c/!(z)/v",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_z_v_should_match_c_z_v() {
    assert!(is_match_with(
        "c/z/v",
        "c/*(z)/v",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_z_v_should_match_c_z_v_2() {
    assert!(is_match_with(
        "c/z/v",
        "c/+(z)/v",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_z_v_should_match_c_z_v_3() {
    assert!(is_match_with(
        "c/z/v",
        "c/@(z)/v",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn c_z_v_should_match_c_z_v_4() {
    assert!(is_match_with(
        "c/z/v",
        "c/z/v",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn cc_a_should_not_match_b_a_a() {
    assert!(!is_match_with(
        "cc.a",
        "(b|a).(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn cc_a_should_not_match_b_a_a_2() {
    assert!(!is_match_with(
        "cc.a",
        "@(b|a).@(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ccc_should_match_a() {
    assert!(is_match_with(
        "ccc",
        "!(a)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ccc_should_not_match_a_b() {
    assert!(!is_match_with(
        "ccc",
        "a!(b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn cow_should_match() {
    assert!(is_match_with(
        "cow",
        "!(*.*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn cow_should_not_match() {
    assert!(!is_match_with(
        "cow",
        "!(*.*).",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn cow_should_not_match_2() {
    assert!(!is_match_with(
        "cow",
        ".!(*.*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn cz_should_not_match_a() {
    assert!(!is_match_with(
        "cz",
        "a!(*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn cz_should_not_match_a_z() {
    assert!(!is_match_with(
        "cz",
        "a!(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn cz_should_not_match_a_z_2() {
    assert!(!is_match_with(
        "cz",
        "a*!(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn cz_should_not_match_a_z_3() {
    assert!(!is_match_with(
        "cz",
        "a*(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn cz_should_not_match_a_z_4() {
    assert!(!is_match_with(
        "cz",
        "a**(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn cz_should_not_match_a_z_5() {
    assert!(!is_match_with(
        "cz",
        "a*@(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn cz_should_not_match_a_z_6() {
    assert!(!is_match_with(
        "cz",
        "a+(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn cz_should_not_match_a_z_7() {
    assert!(!is_match_with(
        "cz",
        "a?(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn cz_should_not_match_a_z_8() {
    assert!(!is_match_with(
        "cz",
        "a@(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn d_a_d_should_not_match_a_b() {
    assert!(!is_match_with(
        "d.a.d",
        "!(*.[a-b]*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn d_a_d_should_match_a_b_a_b() {
    assert!(is_match_with(
        "d.a.d",
        "!(*[a-b].[a-b]*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn d_a_d_should_not_match_a_b_2() {
    assert!(!is_match_with(
        "d.a.d",
        "!*.(a|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn d_a_d_should_match_a_b() {
    assert!(is_match_with(
        "d.a.d",
        "!*.*(a|b)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn d_a_d_should_match_a() {
    assert!(is_match_with(
        "d.a.d",
        "*.!(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn d_a_d_should_match_b_d() {
    assert!(is_match_with(
        "d.a.d",
        "*.+(b|d)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn d_d_should_match_a_b_c() {
    assert!(is_match_with(
        "d.d",
        "!(*.a|*.b|*.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn d_d_should_match_a_b_c_2() {
    assert!(is_match_with(
        "d.d",
        "*!(.a|.b|.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn d_d_should_match_a_b_c_3() {
    assert!(is_match_with(
        "d.d",
        "*.!(a|b|c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn d_d_should_not_match_a_b_ab_a_b_c_d() {
    assert!(!is_match_with(
        "d.d",
        "*.(a|b|@(ab|a*@(b))*(c)d)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn d_js_d_should_match_js() {
    assert!(is_match_with(
        "d.js.d",
        "!(*.js)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn d_js_d_should_match_js_2() {
    assert!(is_match_with(
        "d.js.d",
        "*!(.js)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn d_js_d_should_match_js_3() {
    assert!(is_match_with(
        "d.js.d",
        "*.!(js)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn dd_aa_d_should_not_match_b_a_a() {
    assert!(!is_match_with(
        "dd.aa.d",
        "(b|a).(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn dd_aa_d_should_not_match_b_a_a_2() {
    assert!(!is_match_with(
        "dd.aa.d",
        "@(b|a).@(a)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn def_should_not_match_ef() {
    assert!(!is_match_with(
        "def",
        "()ef",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn e_e_should_match_a_b_c() {
    assert!(is_match_with(
        "e.e",
        "!(*.a|*.b|*.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn e_e_should_match_a_b_c_2() {
    assert!(is_match_with(
        "e.e",
        "*!(.a|.b|.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn e_e_should_match_a_b_c_3() {
    assert!(is_match_with(
        "e.e",
        "*.!(a|b|c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn e_e_should_not_match_a_b_ab_a_b_c_d() {
    assert!(!is_match_with(
        "e.e",
        "*.(a|b|@(ab|a*@(b))*(c)d)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ef_should_match_ef() {
    assert!(is_match_with(
        "ef",
        "()ef",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn effgz_should_match_b_c_d_e_f_g_h_i_j_k() {
    assert!(is_match_with(
        "effgz",
        "@(b+(c)d|e*(f)g?|?(h)i@(j|k))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn efgz_should_match_b_c_d_e_f_g_h_i_j_k() {
    assert!(is_match_with(
        "efgz",
        "@(b+(c)d|e*(f)g?|?(h)i@(j|k))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn egz_should_match_b_c_d_e_f_g_h_i_j_k() {
    assert!(is_match_with(
        "egz",
        "@(b+(c)d|e*(f)g?|?(h)i@(j|k))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn egz_should_not_match_b_c_d_e_f_g_h_i_j_k() {
    assert!(!is_match_with(
        "egz",
        "@(b+(c)d|e+(f)g?|?(h)i@(j|k))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn egzefffgzbcdij_should_match_b_c_d_e_f_g_h_i_j_k() {
    assert!(is_match_with(
        "egzefffgzbcdij",
        "*(b+(c)d|e*(f)g?|?(h)i@(j|k))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn f_should_not_match_f_o() {
    assert!(!is_match_with(
        "f",
        "!(f!(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn f_should_match_f_o() {
    assert!(is_match_with(
        "f",
        "!(f(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn f_should_not_match_f() {
    assert!(!is_match_with(
        "f",
        "!(f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn f_should_not_match_f_2() {
    assert!(!is_match_with(
        "f",
        "*(!(f))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn f_should_not_match_f_3() {
    assert!(!is_match_with(
        "f",
        "+(!(f))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn f_a_should_not_match_a_b_c() {
    assert!(!is_match_with(
        "f.a",
        "!(*.a|*.b|*.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn f_a_should_match_a_b_c() {
    assert!(is_match_with(
        "f.a",
        "*!(.a|.b|.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn f_a_should_not_match_a_b_c_2() {
    assert!(!is_match_with(
        "f.a",
        "*.!(a|b|c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn f_f_should_match_a_b_c() {
    assert!(is_match_with(
        "f.f",
        "!(*.a|*.b|*.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn f_f_should_match_a_b_c_2() {
    assert!(is_match_with(
        "f.f",
        "*!(.a|.b|.c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn f_f_should_match_a_b_c_3() {
    assert!(is_match_with(
        "f.f",
        "*.!(a|b|c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn f_f_should_not_match_a_b_ab_a_b_c_d() {
    assert!(!is_match_with(
        "f.f",
        "*.(a|b|@(ab|a*@(b))*(c)d)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn fa_should_not_match_f_o() {
    assert!(!is_match_with(
        "fa",
        "!(f!(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn fa_should_match_f_o() {
    assert!(is_match_with(
        "fa",
        "!(f(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn fb_should_not_match_f_o() {
    assert!(!is_match_with(
        "fb",
        "!(f!(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn fb_should_match_f_o() {
    assert!(is_match_with(
        "fb",
        "!(f(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn fff_should_match_f() {
    assert!(is_match_with(
        "fff",
        "!(f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn fff_should_match_f_2() {
    assert!(is_match_with(
        "fff",
        "*(!(f))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn fff_should_match_f_3() {
    assert!(is_match_with(
        "fff",
        "+(!(f))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn fffooofoooooffoofffooofff_should_match_f_o() {
    assert!(is_match_with(
        "fffooofoooooffoofffooofff",
        "*(*(f)*(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ffo_should_match_f_o() {
    assert!(is_match_with(
        "ffo",
        "*(f*(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn file_c_should_not_match_c_c() {
    assert!(!is_match_with(
        "file.C",
        "*.c?(c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn file_c_should_match_c_c() {
    assert!(is_match_with(
        "file.c",
        "*.c?(c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn file_cc_should_match_c_c() {
    assert!(is_match_with(
        "file.cc",
        "*.c?(c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn file_ccc_should_not_match_c_c() {
    assert!(!is_match_with(
        "file.ccc",
        "*.c?(c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn fo_should_match_f_o() {
    assert!(is_match_with(
        "fo",
        "!(f!(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn fo_should_not_match_f_o() {
    assert!(!is_match_with(
        "fo",
        "!(f(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn fofo_should_match_f_o() {
    assert!(is_match_with(
        "fofo",
        "*(f*(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn fofoofoofofoo_should_match_fo_foo() {
    assert!(is_match_with(
        "fofoofoofofoo",
        "*(fo|foo)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn fofoofoofofoo_should_match_fo_foo_2() {
    assert!(is_match_with(
        "fofoofoofofoo",
        "*(fo|foo)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_match_foo() {
    assert!(is_match_with(
        "foo",
        "!(!(foo))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_match_f() {
    assert!(is_match_with(
        "foo",
        "!(f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_not_match_foo() {
    assert!(!is_match_with(
        "foo",
        "!(foo)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_not_match_foo_2() {
    assert!(!is_match_with(
        "foo",
        "!(foo)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_not_match_foo_3() {
    assert!(!is_match_with(
        "foo",
        "!(foo)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_not_match_foo_4() {
    assert!(!is_match_with(
        "foo",
        "!(foo)+",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_not_match_foo_b() {
    assert!(!is_match_with(
        "foo",
        "!(foo)b*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_match_x() {
    assert!(is_match_with(
        "foo",
        "!(x)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_match_x_2() {
    assert!(is_match_with(
        "foo",
        "!(x)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_match() {
    assert!(is_match_with("foo", "*", r#"{"bash":true,"windows":true}"#));
}

#[test]
fn foo_should_match_f_2() {
    assert!(is_match_with(
        "foo",
        "*(!(f))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_not_match_foo_5() {
    assert!(!is_match_with(
        "foo",
        "*(!(foo))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_not_match_a_a_c() {
    assert!(!is_match_with(
        "foo",
        "*(@(a))a@(c)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_match_foo_2() {
    assert!(is_match_with(
        "foo",
        "*(@(foo))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_not_match_a_b() {
    assert!(!is_match_with(
        "foo",
        "*(a|b\\[)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_match_a_b_f() {
    assert!(is_match_with(
        "foo",
        "*(a|b\\[)|f*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_match_a_b_f_2() {
    assert!(is_match_with(
        "foo",
        "@(*(a|b\\[)|f*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_not_match() {
    assert!(!is_match_with(
        "foo",
        "*/*/*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_not_match_f() {
    assert!(!is_match_with(
        "foo",
        "*f",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_match_foo_3() {
    assert!(is_match_with(
        "foo",
        "*foo*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_match_f_3() {
    assert!(is_match_with(
        "foo",
        "+(!(f))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_not_match_2() {
    assert!(!is_match_with(
        "foo",
        "??",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_match_2() {
    assert!(is_match_with(
        "foo",
        "???",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_not_match_bar() {
    assert!(!is_match_with(
        "foo",
        "bar",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_match_f_4() {
    assert!(is_match_with(
        "foo",
        "f*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_not_match_fo() {
    assert!(!is_match_with(
        "foo",
        "fo",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_match_foo_4() {
    assert!(is_match_with(
        "foo",
        "foo",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_should_match_foo_5() {
    assert!(is_match_with(
        "foo*",
        "foo\\*",
        r#"{"bash":true,"windows":false}"#
    ));
}

#[test]
fn foo_bar_should_match_foo_bar() {
    assert!(is_match_with(
        "foo*bar",
        "foo\\*bar",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_js_should_not_match_foo_js() {
    assert!(!is_match_with(
        "foo.js",
        "!(foo).js",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_js_js_should_match_js() {
    assert!(is_match_with(
        "foo.js.js",
        "*.!(js)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_js_js_should_not_match_js() {
    assert!(!is_match_with(
        "foo.js.js",
        "*.!(js)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_js_js_should_not_match_js_js() {
    assert!(!is_match_with(
        "foo.js.js",
        "*.!(js)*.!(js)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_js_js_should_not_match_js_2() {
    assert!(!is_match_with(
        "foo.js.js",
        "*.!(js)+",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_txt_should_match_bar_txt() {
    assert!(is_match_with(
        "foo.txt",
        "**/!(bar).txt",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_bar_should_not_match() {
    assert!(!is_match_with(
        "foo/bar",
        "*/*/*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_bar_should_match_foo_foo() {
    assert!(is_match_with(
        "foo/bar",
        "foo/!(foo)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_bar_should_match_foo() {
    assert!(is_match_with(
        "foo/bar",
        "foo/*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_bar_should_match_foo_bar_2() {
    assert!(is_match_with(
        "foo/bar",
        "foo/bar",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_bar_should_not_match_foo_bar() {
    assert!(!is_match_with(
        "foo/bar",
        "foo?bar",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_bar_should_match_foo_bar_3() {
    assert!(is_match_with(
        "foo/bar",
        "foo[/]bar",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_bar_baz_jsx_should_match_foo_bar_js_jsx() {
    assert!(is_match_with(
        "foo/bar/baz.jsx",
        "foo/bar/**/*.+(js|jsx)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_bar_baz_jsx_should_match_foo_bar_js_jsx_2() {
    assert!(is_match_with(
        "foo/bar/baz.jsx",
        "foo/bar/*.+(js|jsx)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_bb_aa_rr_should_match() {
    assert!(is_match_with(
        "foo/bb/aa/rr",
        "**/**/**",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_bb_aa_rr_should_match_2() {
    assert!(is_match_with(
        "foo/bb/aa/rr",
        "*/*/*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_bba_arr_should_match() {
    assert!(is_match_with(
        "foo/bba/arr",
        "*/*/*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_bba_arr_should_match_foo() {
    assert!(is_match_with(
        "foo/bba/arr",
        "foo*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_bba_arr_should_match_foo_2() {
    assert!(is_match_with(
        "foo/bba/arr",
        "foo**",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_bba_arr_should_match_foo_3() {
    assert!(is_match_with(
        "foo/bba/arr",
        "foo/*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_bba_arr_should_match_foo_4() {
    assert!(is_match_with(
        "foo/bba/arr",
        "foo/**",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_bba_arr_should_match_foo_arr() {
    assert!(is_match_with(
        "foo/bba/arr",
        "foo/**arr",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_bba_arr_should_not_match_foo_z() {
    assert!(!is_match_with(
        "foo/bba/arr",
        "foo/**z",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_bba_arr_should_match_foo_arr_2() {
    assert!(is_match_with(
        "foo/bba/arr",
        "foo/*arr",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_bba_arr_should_not_match_foo_z_2() {
    assert!(!is_match_with(
        "foo/bba/arr",
        "foo/*z",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foob_should_not_match_foo_b() {
    assert!(!is_match_with(
        "foob",
        "!(foo)b*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foob_should_not_match_foo_bb() {
    assert!(!is_match_with(
        "foob",
        "(foo)bb",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foobar_should_match_foo() {
    assert!(is_match_with(
        "foobar",
        "!(foo)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foobar_should_not_match_foo() {
    assert!(!is_match_with(
        "foobar",
        "!(foo)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foobar_should_not_match_foo_2() {
    assert!(!is_match_with(
        "foobar",
        "!(foo)*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foobar_should_not_match_foo_b() {
    assert!(!is_match_with(
        "foobar",
        "!(foo)b*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foobar_should_match_foo_2() {
    assert!(is_match_with(
        "foobar",
        "*(!(foo))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foobar_should_match_ob_a_r() {
    assert!(is_match_with(
        "foobar",
        "*ob*a*r*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foobar_should_match_foo_bar() {
    assert!(is_match_with(
        "foobar",
        "foo*bar",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foobb_should_not_match_foo_b() {
    assert!(!is_match_with(
        "foobb",
        "!(foo)b*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foobb_should_match_foo_bb() {
    assert!(is_match_with(
        "foobb",
        "(foo)bb",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foo_bb_should_match_foo_bb() {
    assert!(is_match_with(
        "(foo)bb",
        "\\(foo\\)bb",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foofoofo_should_match_foo_f_fo_f_of_o() {
    assert!(is_match_with(
        "foofoofo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foofoofo_should_match_foo_f_fo_f_of_o_2() {
    assert!(is_match_with(
        "foofoofo",
        "@(foo|f|fo)*(f|of+(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn fooofoofofooo_should_match_f_o() {
    assert!(is_match_with(
        "fooofoofofooo",
        "*(f*(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foooofo_should_match_f_o() {
    assert!(is_match_with(
        "foooofo",
        "*(f*(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foooofof_should_match_f_o() {
    assert!(is_match_with(
        "foooofof",
        "*(f*(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foooofof_should_not_match_f_o() {
    assert!(!is_match_with(
        "foooofof",
        "*(f+(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foooofofx_should_not_match_f_o() {
    assert!(!is_match_with(
        "foooofofx",
        "*(f*(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foooxfooxfoxfooox_should_match_f_o_x() {
    assert!(is_match_with(
        "foooxfooxfoxfooox",
        "*(f*(o)x)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foooxfooxfxfooox_should_match_f_o_x() {
    assert!(is_match_with(
        "foooxfooxfxfooox",
        "*(f*(o)x)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foooxfooxofoxfooox_should_not_match_f_o_x() {
    assert!(!is_match_with(
        "foooxfooxofoxfooox",
        "*(f*(o)x)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foot_should_match_z_x() {
    assert!(is_match_with(
        "foot",
        "@(!(z*)|*x)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn foox_should_match_z_x() {
    assert!(is_match_with(
        "foox",
        "@(!(z*)|*x)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn fz_should_not_match_z() {
    assert!(!is_match_with(
        "fz",
        "*(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn fz_should_not_match_z_2() {
    assert!(!is_match_with(
        "fz",
        "+(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn fz_should_not_match_z_3() {
    assert!(!is_match_with(
        "fz",
        "?(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn moo_cow_should_not_match_moo_cow() {
    assert!(!is_match_with(
        "moo.cow",
        "!(moo).!(cow)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn moo_cow_should_not_match() {
    assert!(!is_match_with(
        "moo.cow",
        "!(*).!(*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn moo_cow_should_not_match_2() {
    assert!(!is_match_with(
        "moo.cow",
        "!(*.*).!(*.*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn mad_moo_cow_should_not_match() {
    assert!(!is_match_with(
        "mad.moo.cow",
        "!(*.*).!(*.*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn mad_moo_cow_should_not_match_2() {
    assert!(!is_match_with(
        "mad.moo.cow",
        ".!(*.*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn makefile_should_match_c_h_makefile_in_config_readme() {
    assert!(is_match_with(
        "Makefile",
        "!(*.c|*.h|Makefile.in|config*|README)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn makefile_in_should_not_match_c_h_makefile_in_config_readme() {
    assert!(!is_match_with(
        "Makefile.in",
        "!(*.c|*.h|Makefile.in|config*|README)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn moo_should_match() {
    assert!(is_match_with(
        "moo",
        "!(*.*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn moo_should_not_match() {
    assert!(!is_match_with(
        "moo",
        "!(*.*).",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn moo_should_not_match_2() {
    assert!(!is_match_with(
        "moo",
        ".!(*.*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn moo_cow_should_not_match_3() {
    assert!(!is_match_with(
        "moo.cow",
        "!(*.*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn moo_cow_should_not_match_4() {
    assert!(!is_match_with(
        "moo.cow",
        "!(*.*).",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn moo_cow_should_not_match_5() {
    assert!(!is_match_with(
        "moo.cow",
        ".!(*.*)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn mucca_pazza_should_not_match_mu_c_pa_z() {
    assert!(!is_match_with(
        "mucca.pazza",
        "mu!(*(c))?.pa!(*(z))?",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ofoofo_should_match_of_o() {
    assert!(is_match_with(
        "ofoofo",
        "*(of+(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ofoofo_should_match_of_o_f() {
    assert!(is_match_with(
        "ofoofo",
        "*(of+(o)|f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ofooofoofofooo_should_not_match_f_o() {
    assert!(!is_match_with(
        "ofooofoofofooo",
        "*(f*(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ofoooxoofxo_should_match_of_o_x_o() {
    assert!(is_match_with(
        "ofoooxoofxo",
        "*(*(of*(o)x)o)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ofoooxoofxoofoooxoofxo_should_match_of_o_x_o() {
    assert!(is_match_with(
        "ofoooxoofxoofoooxoofxo",
        "*(*(of*(o)x)o)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ofoooxoofxoofoooxoofxofo_should_not_match_of_o_x_o() {
    assert!(!is_match_with(
        "ofoooxoofxoofoooxoofxofo",
        "*(*(of*(o)x)o)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ofoooxoofxoofoooxoofxoo_should_match_of_o_x_o() {
    assert!(is_match_with(
        "ofoooxoofxoofoooxoofxoo",
        "*(*(of*(o)x)o)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ofoooxoofxoofoooxoofxooofxofxo_should_match_of_o_x_o() {
    assert!(is_match_with(
        "ofoooxoofxoofoooxoofxooofxofxo",
        "*(*(of*(o)x)o)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ofxoofxo_should_match_of_o_x_o() {
    assert!(is_match_with(
        "ofxoofxo",
        "*(*(of*(o)x)o)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn oofooofo_should_match_of_oof_o() {
    assert!(is_match_with(
        "oofooofo",
        "*(of|oof+(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ooo_should_match_f() {
    assert!(is_match_with(
        "ooo",
        "!(f)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ooo_should_match_f_2() {
    assert!(is_match_with(
        "ooo",
        "*(!(f))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn ooo_should_match_f_3() {
    assert!(is_match_with(
        "ooo",
        "+(!(f))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn oxfoxfox_should_not_match_oxf_ox() {
    assert!(!is_match_with(
        "oxfoxfox",
        "*(oxf+(ox))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn oxfoxoxfox_should_match_oxf_ox() {
    assert!(is_match_with(
        "oxfoxoxfox",
        "*(oxf+(ox))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn para_should_match_para_0_9() {
    assert!(is_match_with(
        "para",
        "para*([0-9])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn para_should_not_match_para_0_9() {
    assert!(!is_match_with(
        "para",
        "para+([0-9])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn para_38_should_match_para_00_09() {
    assert!(is_match_with(
        "para.38",
        "para!(*.[00-09])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn para_graph_should_match_para_0_9() {
    assert!(is_match_with(
        "para.graph",
        "para!(*.[0-9])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn para13829383746592_should_match_para_0_9() {
    assert!(is_match_with(
        "para13829383746592",
        "para*([0-9])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn para381_should_not_match_para_345_99_1() {
    assert!(!is_match_with(
        "para381",
        "para?([345]|99)1",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn para39_should_match_para_0_9() {
    assert!(is_match_with(
        "para39",
        "para!(*.[0-9])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn para987346523_should_match_para_0_9() {
    assert!(is_match_with(
        "para987346523",
        "para+([0-9])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn para991_should_match_para_345_99_1() {
    assert!(is_match_with(
        "para991",
        "para?([345]|99)1",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn paragraph_should_match_para_0_9() {
    assert!(is_match_with(
        "paragraph",
        "para!(*.[0-9])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn paragraph_should_not_match_para_0_9() {
    assert!(!is_match_with(
        "paragraph",
        "para*([0-9])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn paragraph_should_match_para_chute_graph() {
    assert!(is_match_with(
        "paragraph",
        "para@(chute|graph)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn paramour_should_not_match_para_chute_graph() {
    assert!(!is_match_with(
        "paramour",
        "para@(chute|graph)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn parse_y_should_match_c_h_makefile_in_config_readme() {
    assert!(is_match_with(
        "parse.y",
        "!(*.c|*.h|Makefile.in|config*|README)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn shell_c_should_not_match_c_h_makefile_in_config_readme() {
    assert!(!is_match_with(
        "shell.c",
        "!(*.c|*.h|Makefile.in|config*|README)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn vms_file_should_not_match_1_9_0_9() {
    assert!(!is_match_with(
        "VMS.FILE;",
        "*\\;[1-9]*([0-9])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn vms_file_0_should_not_match_1_9_0_9() {
    assert!(!is_match_with(
        "VMS.FILE;0",
        "*\\;[1-9]*([0-9])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn vms_file_9_should_match_1_9_0_9() {
    assert!(is_match_with(
        "VMS.FILE;9",
        "*\\;[1-9]*([0-9])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn vms_file_1_should_match_1_9_0_9() {
    assert!(is_match_with(
        "VMS.FILE;1",
        "*\\;[1-9]*([0-9])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn vms_file_1_should_match_1_9_0_9_2() {
    assert!(is_match_with(
        "VMS.FILE;1",
        "*;[1-9]*([0-9])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn vms_file_139_should_match_1_9_0_9() {
    assert!(is_match_with(
        "VMS.FILE;139",
        "*\\;[1-9]*([0-9])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn vms_file_1n_should_not_match_1_9_0_9() {
    assert!(!is_match_with(
        "VMS.FILE;1N",
        "*\\;[1-9]*([0-9])",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn xfoooofof_should_not_match_f_o() {
    assert!(!is_match_with(
        "xfoooofof",
        "*(f*(o))",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn xxx_adobe_courier_bold_o_normal_12_120_75_75_m_70_iso8859_1_should_mat() {
    assert!(is_match_with(
        "XXX/adobe/courier/bold/o/normal//12/120/75/75/m/70/iso8859/1",
        "XXX/*/*/*/*/*/*/12/*/*/*/m/*/*/*",
        r#"{"bash":true,"windows":false}"#
    ));
}

#[test]
fn xxx_adobe_courier_bold_o_normal_12_120_75_75_x_70_iso8859_1_should_not() {
    assert!(!is_match_with(
        "XXX/adobe/courier/bold/o/normal//12/120/75/75/X/70/iso8859/1",
        "XXX/*/*/*/*/*/*/12/*/*/*/m/*/*/*",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn z_should_match_z() {
    assert!(is_match_with(
        "z",
        "*(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn z_should_match_z_2() {
    assert!(is_match_with(
        "z",
        "+(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn z_should_match_z_3() {
    assert!(is_match_with(
        "z",
        "?(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn zf_should_not_match_z() {
    assert!(!is_match_with(
        "zf",
        "*(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn zf_should_not_match_z_2() {
    assert!(!is_match_with(
        "zf",
        "+(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn zf_should_not_match_z_3() {
    assert!(!is_match_with(
        "zf",
        "?(z)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn zoot_should_not_match_z_x() {
    assert!(!is_match_with(
        "zoot",
        "@(!(z*)|*x)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn zoox_should_match_z_x() {
    assert!(is_match_with(
        "zoox",
        "@(!(z*)|*x)",
        r#"{"bash":true,"windows":true}"#
    ));
}

#[test]
fn zz_should_not_match_a_b() {
    assert!(!is_match_with(
        "zz",
        "(a+|b)*",
        r#"{"bash":true,"windows":true}"#
    ));
}
