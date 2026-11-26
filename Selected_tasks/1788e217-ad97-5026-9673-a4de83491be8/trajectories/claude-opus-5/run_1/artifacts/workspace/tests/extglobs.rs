// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/extglobs.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_escape_special_characters_immediately_following_opening_parens() {
    assert!(is_match("cbz", "c!(.)z"));
    assert!(!is_match("cbz", "c!(*)z"));
    assert!(is_match("cccz", "c!(b*)z"));
    assert!(is_match("cbz", "c!(+)z"));
    assert!(is_match("cbz", "c!(?)z"));
    assert!(is_match("cbz", "c!(@)z"));
}

#[test]
fn should_not_convert_capture_groups_to_extglobs() {
    assert!(!is_match("c/z", "c!(?:foo)?z"));
    assert!(is_match("c!fooz", "c!(?:foo)?z"));
    assert!(is_match("c!z", "c!(?:foo)?z"));
}

#[test]
fn should_support_negation_extglobs_as_the_entire_pattern() {
    assert!(!is_match("abc", "!(abc)"));
    assert!(!is_match("a", "!(a)"));
    assert!(is_match("aa", "!(a)"));
    assert!(is_match("b", "!(a)"));
}

#[test]
fn should_support_negation_extglobs_as_part_of_a_pattern() {
    assert!(is_match("aac", "a!(b)c"));
    assert!(!is_match("abc", "a!(b)c"));
    assert!(is_match("acc", "a!(b)c"));
    assert!(is_match("abz", "a!(z)"));
    assert!(!is_match("az", "a!(z)"));
}

#[test]
fn should_support_excluding_dots_with_negation_extglobs() {
    assert!(!is_match("a.", "a!(.)"));
    assert!(!is_match(".a", "!(.)a"));
    assert!(!is_match("a.c", "a!(.)c"));
    assert!(is_match("abc", "a!(.)c"));
}

#[test]
fn should_support_stars_in_negation_extglobs() {
    assert!(!is_match("/file.d.ts", "/!(*.d).ts"));
    assert!(is_match("/file.ts", "/!(*.d).ts"));
    assert!(is_match("/file.something.ts", "/!(*.d).ts"));
    assert!(is_match("/file.d.something.ts", "/!(*.d).ts"));
    assert!(is_match("/file.dhello.ts", "/!(*.d).ts"));
    assert!(!is_match("/file.d.ts", "**/!(*.d).ts"));
    assert!(is_match("/file.ts", "**/!(*.d).ts"));
    assert!(is_match("/file.something.ts", "**/!(*.d).ts"));
    assert!(is_match("/file.d.something.ts", "**/!(*.d).ts"));
    assert!(is_match("/file.dhello.ts", "**/!(*.d).ts"));
}

#[test]
fn should_support_stars_in_negation_extglobs_with_expression_after_closin() {
    assert!(!is_match("/file.d.ts", "/!(*.d).{ts,tsx}"));
    assert!(is_match("/file.ts", "/!(*.d).{ts,tsx}"));
    assert!(is_match("/file.something.ts", "/!(*.d).{ts,tsx}"));
    assert!(is_match("/file.d.something.ts", "/!(*.d).{ts,tsx}"));
    assert!(is_match("/file.dhello.ts", "/!(*.d).{ts,tsx}"));
    assert!(!is_match("/file.d.ts", "/!(*.d).@(ts)"));
    assert!(is_match("/file.ts", "/!(*.d).@(ts)"));
    assert!(is_match("/file.something.ts", "/!(*.d).@(ts)"));
    assert!(is_match("/file.d.something.ts", "/!(*.d).@(ts)"));
    assert!(is_match("/file.dhello.ts", "/!(*.d).@(ts)"));
}

#[test]
fn should_support_negation_extglobs_in_patterns_with_slashes() {
    assert!(!is_match("foo/abc", "foo/!(abc)"));
    assert!(is_match("foo/bar", "foo/!(abc)"));
    assert!(!is_match("a/z", "a/!(z)"));
    assert!(is_match("a/b", "a/!(z)"));
    assert!(!is_match("c/z/v", "c/!(z)/v"));
    assert!(is_match("c/a/v", "c/!(z)/v"));
    assert!(is_match("a/a", "!(b/a)"));
    assert!(!is_match("b/a", "!(b/a)"));
    assert!(!is_match("foo/bar", "!(!(foo))*"));
    assert!(is_match("a/a", "!(b/a)"));
    assert!(!is_match("b/a", "!(b/a)"));
    assert!(is_match("a/a", "(!(b/a))"));
    assert!(is_match("a/a", "!((b/a))"));
    assert!(!is_match("b/a", "!((b/a))"));
    assert!(!is_match("a/a", "(!(?:b/a))"));
    assert!(!is_match("b/a", "!((?:b/a))"));
    assert!(is_match("a/a", "!(b/(a))"));
    assert!(!is_match("b/a", "!(b/(a))"));
    assert!(is_match("a/a", "!(b/a)"));
    assert!(!is_match("b/a", "!(b/a)"));
}

#[test]
fn should_not_match_slashes_with_extglobs_that_do_not_have_slashes() {
    assert!(!is_match("c/z", "c!(z)"));
    assert!(!is_match("c/z", "c!(z)z"));
    assert!(!is_match("c/z", "c!(.)z"));
    assert!(!is_match("c/z", "c!(*)z"));
    assert!(!is_match("c/z", "c!(+)z"));
    assert!(!is_match("c/z", "c!(?)z"));
    assert!(!is_match("c/z", "c!(@)z"));
}

#[test]
fn should_support_matching_slashes_with_extglobs_that_have_slashes() {
    assert!(!is_match("c/z", "a!(z)"));
    assert!(!is_match("c/z", "c!(.)z"));
    assert!(!is_match("c/z", "c!(/)z"));
    assert!(!is_match("c/z", "c!(/z)z"));
    assert!(!is_match("c/b", "c!(/z)z"));
    assert!(is_match("c/b/z", "c!(/z)z"));
}

#[test]
fn should_support_negation_extglobs_following() {
    assert!(is_match("abc", "!!(abc)"));
    assert!(!is_match("abc", "!!!(abc)"));
    assert!(is_match("abc", "!!!!(abc)"));
    assert!(!is_match("abc", "!!!!!(abc)"));
    assert!(is_match("abc", "!!!!!!(abc)"));
    assert!(!is_match("abc", "!!!!!!!(abc)"));
    assert!(is_match("abc", "!!!!!!!!(abc)"));
}

#[test]
fn should_support_nested_negation_extglobs() {
    assert!(is_match("abc", "!(!(abc))"));
    assert!(!is_match("abc", "!(!(!(abc)))"));
    assert!(is_match("abc", "!(!(!(!(abc))))"));
    assert!(!is_match("abc", "!(!(!(!(!(abc)))))"));
    assert!(is_match("abc", "!(!(!(!(!(!(abc))))))"));
    assert!(!is_match("abc", "!(!(!(!(!(!(!(abc)))))))"));
    assert!(is_match("abc", "!(!(!(!(!(!(!(!(abc))))))))"));
    assert!(is_match("foo/abc", "foo/!(!(abc))"));
    assert!(!is_match("foo/abc", "foo/!(!(!(abc)))"));
    assert!(is_match("foo/abc", "foo/!(!(!(!(abc))))"));
    assert!(!is_match("foo/abc", "foo/!(!(!(!(!(abc)))))"));
    assert!(is_match("foo/abc", "foo/!(!(!(!(!(!(abc))))))"));
    assert!(!is_match("foo/abc", "foo/!(!(!(!(!(!(!(abc)))))))"));
    assert!(is_match("foo/abc", "foo/!(!(!(!(!(!(!(!(abc))))))))"));
}

#[test]
fn should_support_multiple_extglobs_in_a_pattern() {
    assert!(!is_match("moo.cow", "!(moo).!(cow)"));
    assert!(!is_match("foo.cow", "!(moo).!(cow)"));
    assert!(!is_match("moo.bar", "!(moo).!(cow)"));
    assert!(is_match("foo.bar", "!(moo).!(cow)"));
    assert!(!is_match("a   ", "@(!(a) )*"));
    assert!(!is_match("a   b", "@(!(a) )*"));
    assert!(!is_match("a  b", "@(!(a) )*"));
    assert!(!is_match("a  ", "@(!(a) )*"));
    assert!(!is_match("a ", "@(!(a) )*"));
    assert!(!is_match("a", "@(!(a) )*"));
    assert!(!is_match("aa", "@(!(a) )*"));
    assert!(!is_match("b", "@(!(a) )*"));
    assert!(!is_match("bb", "@(!(a) )*"));
    assert!(is_match(" a ", "@(!(a) )*"));
    assert!(is_match("b  ", "@(!(a) )*"));
    assert!(is_match("b ", "@(!(a) )*"));
    assert!(!is_match("c/z", "a*!(z)"));
    assert!(is_match("abz", "a*!(z)"));
    assert!(is_match("az", "a*!(z)"));
    assert!(!is_match("a", "!(a*)"));
    assert!(!is_match("aa", "!(a*)"));
    assert!(!is_match("ab", "!(a*)"));
    assert!(is_match("b", "!(a*)"));
    assert!(!is_match("a", "!(*a*)"));
    assert!(!is_match("aa", "!(*a*)"));
    assert!(!is_match("ab", "!(*a*)"));
    assert!(!is_match("ac", "!(*a*)"));
    assert!(is_match("b", "!(*a*)"));
    assert!(!is_match("a", "!(*a)"));
    assert!(!is_match("aa", "!(*a)"));
    assert!(!is_match("bba", "!(*a)"));
    assert!(is_match("ab", "!(*a)"));
    assert!(is_match("ac", "!(*a)"));
    assert!(is_match("b", "!(*a)"));
    assert!(!is_match("a", "!(*a)*"));
    assert!(!is_match("aa", "!(*a)*"));
    assert!(!is_match("bba", "!(*a)*"));
    assert!(!is_match("ab", "!(*a)*"));
    assert!(!is_match("ac", "!(*a)*"));
    assert!(is_match("b", "!(*a)*"));
    assert!(!is_match("a", "!(a)*"));
    assert!(!is_match("abb", "!(a)*"));
    assert!(is_match("ba", "!(a)*"));
    assert!(is_match("aa", "a!(b)*"));
    assert!(!is_match("ab", "a!(b)*"));
    assert!(!is_match("aba", "a!(b)*"));
    assert!(is_match("ac", "a!(b)*"));
}

#[test]
fn should_multiple_nested_negation_extglobs() {
    assert!(is_match("moo.cow", "!(!(moo)).!(!(cow))"));
}

#[test]
fn should_support_logical_or_inside_negation_extglobs() {
    assert!(!is_match("ac", "!(a|b)c"));
    assert!(!is_match("bc", "!(a|b)c"));
    assert!(is_match("cc", "!(a|b)c"));
}

#[test]
fn should_support_multiple_logical_ors_negation_extglobs() {
    assert!(!is_match("ac.d", "!(a|b)c.!(d|e)"));
    assert!(!is_match("bc.d", "!(a|b)c.!(d|e)"));
    assert!(!is_match("cc.d", "!(a|b)c.!(d|e)"));
    assert!(!is_match("ac.e", "!(a|b)c.!(d|e)"));
    assert!(!is_match("bc.e", "!(a|b)c.!(d|e)"));
    assert!(!is_match("cc.e", "!(a|b)c.!(d|e)"));
    assert!(!is_match("ac.f", "!(a|b)c.!(d|e)"));
    assert!(!is_match("bc.f", "!(a|b)c.!(d|e)"));
    assert!(is_match("cc.f", "!(a|b)c.!(d|e)"));
    assert!(is_match("dc.g", "!(a|b)c.!(d|e)"));
}

#[test]
fn should_support_nested_logical_ors_inside_negation_extglobs() {
    assert!(is_match("ac.d", "!(!(a|b)c.!(d|e))"));
    assert!(is_match("bc.d", "!(!(a|b)c.!(d|e))"));
    assert!(!is_match("cc.d", "!(a|b)c.!(d|e)"));
    assert!(is_match("cc.d", "!(!(a|b)c.!(d|e))"));
    assert!(is_match("cc.d", "!(!(a|b)c.!(d|e))"));
    assert!(is_match("ac.e", "!(!(a|b)c.!(d|e))"));
    assert!(is_match("bc.e", "!(!(a|b)c.!(d|e))"));
    assert!(is_match("cc.e", "!(!(a|b)c.!(d|e))"));
    assert!(is_match("ac.f", "!(!(a|b)c.!(d|e))"));
    assert!(is_match("bc.f", "!(!(a|b)c.!(d|e))"));
    assert!(!is_match("cc.f", "!(!(a|b)c.!(d|e))"));
    assert!(!is_match("dc.g", "!(!(a|b)c.!(d|e))"));
}

#[test]
fn should_support_matching_file_extensions_with() {
    assert!(!is_match(".md", "@(a|b).md"));
    assert!(!is_match("a.js", "@(a|b).md"));
    assert!(!is_match("c.md", "@(a|b).md"));
    assert!(is_match("a.md", "@(a|b).md"));
    assert!(is_match("b.md", "@(a|b).md"));
}

#[test]
fn should_support_matching_file_extensions_with_2() {
    assert!(!is_match(".md", "+(a|b).md"));
    assert!(!is_match("a.js", "+(a|b).md"));
    assert!(!is_match("c.md", "+(a|b).md"));
    assert!(is_match("a.md", "+(a|b).md"));
    assert!(is_match("aa.md", "+(a|b).md"));
    assert!(is_match("ab.md", "+(a|b).md"));
    assert!(is_match("b.md", "+(a|b).md"));
    assert!(is_match("bb.md", "+(a|b).md"));
}

#[test]
fn should_support_matching_file_extensions_with_3() {
    assert!(!is_match("a.js", "*(a|b).md"));
    assert!(!is_match("c.md", "*(a|b).md"));
    assert!(is_match(".md", "*(a|b).md"));
    assert!(is_match("a.md", "*(a|b).md"));
    assert!(is_match("aa.md", "*(a|b).md"));
    assert!(is_match("ab.md", "*(a|b).md"));
    assert!(is_match("b.md", "*(a|b).md"));
    assert!(is_match("bb.md", "*(a|b).md"));
}

#[test]
fn should_support_matching_file_extensions_with_4() {
    assert!(!is_match("a.js", "?(a|b).md"));
    assert!(!is_match("bb.md", "?(a|b).md"));
    assert!(!is_match("c.md", "?(a|b).md"));
    assert!(is_match(".md", "?(a|b).md"));
    assert!(is_match("a.md", "?(a|ab|b).md"));
    assert!(is_match("a.md", "?(a|b).md"));
    assert!(is_match("aa.md", "?(a|aa|b).md"));
    assert!(is_match("ab.md", "?(a|ab|b).md"));
    assert!(is_match("b.md", "?(a|ab|b).md"));
    assert!(is_match("ab", "+(a)?(b)"));
    assert!(is_match("aab", "+(a)?(b)"));
    assert!(is_match("aa", "+(a)?(b)"));
    assert!(is_match("a", "+(a)?(b)"));
}

#[test]
fn should_support_extglobs_ending_with_statechar() {
    assert!(!is_match("ax", "a?(b*)"));
    assert!(is_match("ax", "?(a*|b)"));
}

#[test]
fn should_support_extglobs_ending_with_statechar_2() {
    assert!(!is_match("ax", "a*(b*)"));
    assert!(is_match("ax", "*(a*|b)"));
}

#[test]
fn should_support_extglobs_ending_with_statechar_3() {
    assert!(!is_match("ax", "a@(b*)"));
    assert!(is_match("ax", "@(a*|b)"));
}

#[test]
fn should_support_extglobs_ending_with_statechar_4() {
    assert!(!is_match("ax", "a?(b*)"));
    assert!(is_match("ax", "?(a*|b)"));
}

#[test]
fn should_support_extglobs_ending_with_statechar_5() {
    assert!(is_match("ax", "a!(b*)"));
    assert!(!is_match("ax", "!(a*|b)"));
}

#[test]
fn should_match_nested_directories_with_negation_extglobs() {
    assert!(is_match("a", "!(a/**)"));
    assert!(!is_match("a/", "!(a/**)"));
    assert!(!is_match("a/b", "!(a/**)"));
    assert!(!is_match("a/b/c", "!(a/**)"));
    assert!(is_match("b", "!(a/**)"));
    assert!(is_match("b/c", "!(a/**)"));
    assert!(is_match("a/a", "a/!(b*)"));
    assert!(!is_match("a/b", "a/!(b*)"));
    assert!(!is_match("a/b/c", "a/!(b/*)"));
    assert!(!is_match("a/b/c", "a/!(b*)"));
    assert!(is_match("a/c", "a/!(b*)"));
    assert!(is_match("a/a/", "a/!(b*)/**"));
    assert!(is_match("a/a", "a/!(b*)"));
    assert!(is_match("a/a", "a/!(b*)/**"));
    assert!(!is_match("a/b", "a/!(b*)/**"));
    assert!(!is_match("a/b/c", "a/!(b*)/**"));
    assert!(is_match("a/c", "a/!(b*)/**"));
    assert!(is_match("a/c", "a/!(b*)"));
    assert!(is_match("a/c/", "a/!(b*)/**"));
}

#[test]
fn should_support() {
    assert!(is_match("a", "a*(z)"));
    assert!(is_match("az", "a*(z)"));
    assert!(is_match("azz", "a*(z)"));
    assert!(is_match("azzz", "a*(z)"));
    assert!(!is_match("abz", "a*(z)"));
    assert!(!is_match("cz", "a*(z)"));
    assert!(!is_match("a/a", "*(b/a)"));
    assert!(!is_match("a/b", "*(b/a)"));
    assert!(!is_match("a/c", "*(b/a)"));
    assert!(is_match("b/a", "*(b/a)"));
    assert!(!is_match("b/b", "*(b/a)"));
    assert!(!is_match("b/c", "*(b/a)"));
    assert!(!is_match("cz", "a**(z)"));
    assert!(is_match("abz", "a**(z)"));
    assert!(is_match("az", "a**(z)"));
    assert!(!is_match("c/z/v", "*(z)"));
    assert!(is_match("z", "*(z)"));
    assert!(!is_match("zf", "*(z)"));
    assert!(!is_match("fz", "*(z)"));
    assert!(!is_match("c/a/v", "c/*(z)/v"));
    assert!(is_match("c/z/v", "c/*(z)/v"));
    assert!(!is_match("a.md.js", "*.*(js).js"));
    assert!(is_match("a.js.js", "*.*(js).js"));
}

#[test]
fn should_support_extglobs() {
    assert!(!is_match("a", "a+(z)"));
    assert!(is_match("az", "a+(z)"));
    assert!(!is_match("cz", "a+(z)"));
    assert!(!is_match("abz", "a+(z)"));
    assert!(!is_match("a+z", "a+(z)"));
    assert!(is_match("a+z", "a++(z)"));
    assert!(!is_match("c+z", "a+(z)"));
    assert!(!is_match("a+bz", "a+(z)"));
    assert!(!is_match("az", "+(z)"));
    assert!(!is_match("cz", "+(z)"));
    assert!(!is_match("abz", "+(z)"));
    assert!(!is_match("fz", "+(z)"));
    assert!(is_match("z", "+(z)"));
    assert!(is_match("zz", "+(z)"));
    assert!(is_match("c/z/v", "c/+(z)/v"));
    assert!(is_match("c/zz/v", "c/+(z)/v"));
    assert!(!is_match("c/a/v", "c/+(z)/v"));
}

#[test]
fn should_support_extglobs_2() {
    assert!(is_match("a?z", "a??(z)"));
    assert!(is_match("a.z", "a??(z)"));
    assert!(!is_match("a/z", "a??(z)"));
    assert!(is_match("a?", "a??(z)"));
    assert!(is_match("ab", "a??(z)"));
    assert!(!is_match("a/", "a??(z)"));
    assert!(!is_match("a?z", "a?(z)"));
    assert!(!is_match("abz", "a?(z)"));
    assert!(!is_match("z", "a?(z)"));
    assert!(is_match("a", "a?(z)"));
    assert!(is_match("az", "a?(z)"));
    assert!(!is_match("abz", "?(z)"));
    assert!(!is_match("az", "?(z)"));
    assert!(!is_match("cz", "?(z)"));
    assert!(!is_match("fz", "?(z)"));
    assert!(!is_match("zz", "?(z)"));
    assert!(is_match("z", "?(z)"));
    assert!(!is_match("c/a/v", "c/?(z)/v"));
    assert!(!is_match("c/zz/v", "c/?(z)/v"));
    assert!(is_match("c/z/v", "c/?(z)/v"));
}

#[test]
fn should_support_extglobs_3() {
    assert!(is_match("c/z/v", "c/@(z)/v"));
    assert!(!is_match("c/a/v", "c/@(z)/v"));
    assert!(is_match("moo.cow", "@(*.*)"));
    assert!(!is_match("cz", "a*@(z)"));
    assert!(is_match("abz", "a*@(z)"));
    assert!(is_match("az", "a*@(z)"));
    assert!(!is_match("cz", "a@(z)"));
    assert!(!is_match("abz", "a@(z)"));
    assert!(is_match("az", "a@(z)"));
}

#[test]
fn should_match_exactly_one_of_the_given_pattern() {
    assert!(!is_match("aa.aa", "(b|a).(a)"));
    assert!(!is_match("a.bb", "(b|a).(a)"));
    assert!(!is_match("a.aa.a", "(b|a).(a)"));
    assert!(!is_match("cc.a", "(b|a).(a)"));
    assert!(is_match("a.a", "(b|a).(a)"));
    assert!(!is_match("c.a", "(b|a).(a)"));
    assert!(!is_match("dd.aa.d", "(b|a).(a)"));
    assert!(is_match("b.a", "(b|a).(a)"));
    assert!(!is_match("aa.aa", "@(b|a).@(a)"));
    assert!(!is_match("a.bb", "@(b|a).@(a)"));
    assert!(!is_match("a.aa.a", "@(b|a).@(a)"));
    assert!(!is_match("cc.a", "@(b|a).@(a)"));
    assert!(is_match("a.a", "@(b|a).@(a)"));
    assert!(!is_match("c.a", "@(b|a).@(a)"));
    assert!(!is_match("dd.aa.d", "@(b|a).@(a)"));
    assert!(is_match("b.a", "@(b|a).@(a)"));
}

#[test]
fn should_pass_tests_from_rosenblatt_s_korn_shell_book() {
    assert!(!is_match("", "*(0|1|3|5|7|9)"));
    assert!(is_match("137577991", "*(0|1|3|5|7|9)"));
    assert!(!is_match("2468", "*(0|1|3|5|7|9)"));
    assert!(is_match("file.c", "*.c?(c)"));
    assert!(!is_match("file.C", "*.c?(c)"));
    assert!(is_match("file.cc", "*.c?(c)"));
    assert!(!is_match("file.ccc", "*.c?(c)"));
    assert!(is_match("parse.y", "!(*.c|*.h|Makefile.in|config*|README)"));
    assert!(!is_match(
        "shell.c",
        "!(*.c|*.h|Makefile.in|config*|README)"
    ));
    assert!(is_match(
        "Makefile",
        "!(*.c|*.h|Makefile.in|config*|README)"
    ));
    assert!(!is_match(
        "Makefile.in",
        "!(*.c|*.h|Makefile.in|config*|README)"
    ));
    assert!(!is_match("VMS.FILE;", "*\\;[1-9]*([0-9])"));
    assert!(!is_match("VMS.FILE;0", "*\\;[1-9]*([0-9])"));
    assert!(is_match("VMS.FILE;1", "*\\;[1-9]*([0-9])"));
    assert!(is_match("VMS.FILE;139", "*\\;[1-9]*([0-9])"));
    assert!(!is_match("VMS.FILE;1N", "*\\;[1-9]*([0-9])"));
}

#[test]
fn tests_derived_from_the_pd_ksh_test_suite() {
    assert!(is_match("abcx", "!([*)*"));
    assert!(is_match("abcz", "!([*)*"));
    assert!(is_match("bbc", "!([*)*"));
    assert!(is_match("abcx", "!([[*])*"));
    assert!(is_match("abcz", "!([[*])*"));
    assert!(is_match("bbc", "!([[*])*"));
    assert!(is_match("abcx", "+(a|b\\[)*"));
    assert!(is_match("abcz", "+(a|b\\[)*"));
    assert!(!is_match("bbc", "+(a|b\\[)*"));
    assert!(is_match("abcx", "+(a|b[)*"));
    assert!(is_match("abcz", "+(a|b[)*"));
    assert!(!is_match("bbc", "+(a|b[)*"));
    assert!(!is_match("abcx", "[a*(]*z"));
    assert!(is_match("abcz", "[a*(]*z"));
    assert!(!is_match("bbc", "[a*(]*z"));
    assert!(is_match("aaz", "[a*(]*z"));
    assert!(is_match("aaaz", "[a*(]*z"));
    assert!(!is_match("abcx", "[a*(]*)z"));
    assert!(!is_match("abcz", "[a*(]*)z"));
    assert!(!is_match("bbc", "[a*(]*)z"));
    assert!(!is_match("abc", "+()c"));
    assert!(!is_match("abc", "+()x"));
    assert!(is_match("abc", "+(*)c"));
    assert!(!is_match("abc", "+(*)x"));
    assert!(!is_match("abc", "no-file+(a|b)stuff"));
    assert!(!is_match("abc", "no-file+(a*(c)|b)stuff"));
    assert!(is_match("abd", "a+(b|c)d"));
    assert!(is_match("acd", "a+(b|c)d"));
    assert!(!is_match("abc", "a+(b|c)d"));
    assert!(is_match("abd", "a!(b|B)"));
    assert!(is_match("acd", "a!(@(b|B))"));
    assert!(is_match("ac", "a!(@(b|B))"));
    assert!(!is_match("ab", "a!(@(b|B))"));
    assert!(!is_match("abc", "a!(@(b|B))d"));
    assert!(!is_match("abd", "a!(@(b|B))d"));
    assert!(is_match("acd", "a!(@(b|B))d"));
    assert!(is_match("abd", "a[b*(foo|bar)]d"));
    assert!(!is_match("abc", "a[b*(foo|bar)]d"));
    assert!(!is_match("acd", "a[b*(foo|bar)]d"));
}

#[test]
fn stuff_from_korn_s_book() {
    assert!(!is_match("para", "para+([0-9])"));
    assert!(!is_match("para381", "para?([345]|99)1"));
    assert!(!is_match("paragraph", "para*([0-9])"));
    assert!(!is_match("paramour", "para@(chute|graph)"));
    assert!(is_match("para", "para*([0-9])"));
    assert!(is_match("para.38", "para!(*.[0-9])"));
    assert!(is_match("para.38", "para!(*.[00-09])"));
    assert!(is_match("para.graph", "para!(*.[0-9])"));
    assert!(is_match("para13829383746592", "para*([0-9])"));
    assert!(is_match("para39", "para!(*.[0-9])"));
    assert!(is_match("para987346523", "para+([0-9])"));
    assert!(is_match("para991", "para?([345]|99)1"));
    assert!(is_match("paragraph", "para!(*.[0-9])"));
    assert!(is_match("paragraph", "para@(chute|graph)"));
}

#[test]
fn simple_kleene_star_tests() {
    assert!(!is_match("foo", "*(a|b[)"));
    assert!(!is_match("(", "*(a|b[)"));
    assert!(!is_match(")", "*(a|b[)"));
    assert!(!is_match("|", "*(a|b[)"));
    assert!(is_match("a", "*(a|b)"));
    assert!(is_match("b", "*(a|b)"));
    assert!(is_match("b[", "*(a|b\\[)"));
    assert!(is_match("ab[", "+(a|b\\[)"));
    assert!(!is_match("ab[cde", "+(a|b\\[)"));
    assert!(is_match("ab[cde", "+(a|b\\[)*"));
    assert!(is_match("foo", "*(a|b|f)*"));
    assert!(is_match("foo", "*(a|b|o)*"));
    assert!(is_match("foo", "*(a|b|f|o)"));
    assert!(is_match("*(a|b[)", "\\*\\(a\\|b\\[\\)"));
    assert!(!is_match("foo", "*(a|b)"));
    assert!(!is_match("foo", "*(a|b\\[)"));
    assert!(is_match("foo", "*(a|b\\[)|f*"));
}

#[test]
fn should_support_multiple_extglobs() {
    assert!(is_match("moo.cow", "@(*).@(*)"));
    assert!(is_match("a.a", "*.@(a|b|@(ab|a*@(b))*@(c)d)"));
    assert!(is_match("a.b", "*.@(a|b|@(ab|a*@(b))*@(c)d)"));
    assert!(!is_match("a.c", "*.@(a|b|@(ab|a*@(b))*@(c)d)"));
    assert!(!is_match("a.c.d", "*.@(a|b|@(ab|a*@(b))*@(c)d)"));
    assert!(!is_match("c.c", "*.@(a|b|@(ab|a*@(b))*@(c)d)"));
    assert!(!is_match("a.", "*.@(a|b|@(ab|a*@(b))*@(c)d)"));
    assert!(!is_match("d.d", "*.@(a|b|@(ab|a*@(b))*@(c)d)"));
    assert!(!is_match("e.e", "*.@(a|b|@(ab|a*@(b))*@(c)d)"));
    assert!(!is_match("f.f", "*.@(a|b|@(ab|a*@(b))*@(c)d)"));
    assert!(is_match("a.abcd", "*.@(a|b|@(ab|a*@(b))*@(c)d)"));
    assert!(!is_match("a.a", "!(*.a|*.b|*.c)"));
    assert!(!is_match("a.b", "!(*.a|*.b|*.c)"));
    assert!(!is_match("a.c", "!(*.a|*.b|*.c)"));
    assert!(is_match("a.c.d", "!(*.a|*.b|*.c)"));
    assert!(!is_match("c.c", "!(*.a|*.b|*.c)"));
    assert!(is_match("a.", "!(*.a|*.b|*.c)"));
    assert!(is_match("d.d", "!(*.a|*.b|*.c)"));
    assert!(is_match("e.e", "!(*.a|*.b|*.c)"));
    assert!(is_match("f.f", "!(*.a|*.b|*.c)"));
    assert!(is_match("a.abcd", "!(*.a|*.b|*.c)"));
    assert!(is_match("a.a", "!(*.[^a-c])"));
    assert!(is_match("a.b", "!(*.[^a-c])"));
    assert!(is_match("a.c", "!(*.[^a-c])"));
    assert!(!is_match("a.c.d", "!(*.[^a-c])"));
    assert!(is_match("c.c", "!(*.[^a-c])"));
    assert!(is_match("a.", "!(*.[^a-c])"));
    assert!(!is_match("d.d", "!(*.[^a-c])"));
    assert!(!is_match("e.e", "!(*.[^a-c])"));
    assert!(!is_match("f.f", "!(*.[^a-c])"));
    assert!(is_match("a.abcd", "!(*.[^a-c])"));
    assert!(!is_match("a.a", "!(*.[a-c])"));
    assert!(!is_match("a.b", "!(*.[a-c])"));
    assert!(!is_match("a.c", "!(*.[a-c])"));
    assert!(is_match("a.c.d", "!(*.[a-c])"));
    assert!(!is_match("c.c", "!(*.[a-c])"));
    assert!(is_match("a.", "!(*.[a-c])"));
    assert!(is_match("d.d", "!(*.[a-c])"));
    assert!(is_match("e.e", "!(*.[a-c])"));
    assert!(is_match("f.f", "!(*.[a-c])"));
    assert!(is_match("a.abcd", "!(*.[a-c])"));
    assert!(!is_match("a.a", "!(*.[a-c]*)"));
    assert!(!is_match("a.b", "!(*.[a-c]*)"));
    assert!(!is_match("a.c", "!(*.[a-c]*)"));
    assert!(!is_match("a.c.d", "!(*.[a-c]*)"));
    assert!(!is_match("c.c", "!(*.[a-c]*)"));
    assert!(is_match("a.", "!(*.[a-c]*)"));
    assert!(is_match("d.d", "!(*.[a-c]*)"));
    assert!(is_match("e.e", "!(*.[a-c]*)"));
    assert!(is_match("f.f", "!(*.[a-c]*)"));
    assert!(!is_match("a.abcd", "!(*.[a-c]*)"));
    assert!(!is_match("a.a", "*.!(a|b|c)"));
    assert!(!is_match("a.b", "*.!(a|b|c)"));
    assert!(!is_match("a.c", "*.!(a|b|c)"));
    assert!(is_match("a.c.d", "*.!(a|b|c)"));
    assert!(!is_match("c.c", "*.!(a|b|c)"));
    assert!(is_match("a.", "*.!(a|b|c)"));
    assert!(is_match("d.d", "*.!(a|b|c)"));
    assert!(is_match("e.e", "*.!(a|b|c)"));
    assert!(is_match("f.f", "*.!(a|b|c)"));
    assert!(is_match("a.abcd", "*.!(a|b|c)"));
    assert!(is_match("a.a", "*!(.a|.b|.c)"));
    assert!(is_match("a.b", "*!(.a|.b|.c)"));
    assert!(is_match("a.c", "*!(.a|.b|.c)"));
    assert!(is_match("a.c.d", "*!(.a|.b|.c)"));
    assert!(is_match("c.c", "*!(.a|.b|.c)"));
    assert!(is_match("a.", "*!(.a|.b|.c)"));
    assert!(is_match("d.d", "*!(.a|.b|.c)"));
    assert!(is_match("e.e", "*!(.a|.b|.c)"));
    assert!(is_match("f.f", "*!(.a|.b|.c)"));
    assert!(is_match("a.abcd", "*!(.a|.b|.c)"));
    assert!(!is_match("a.a", "!(*.[a-c])*"));
    assert!(!is_match("a.b", "!(*.[a-c])*"));
    assert!(!is_match("a.c", "!(*.[a-c])*"));
    assert!(!is_match("a.c.d", "!(*.[a-c])*"));
    assert!(!is_match("c.c", "!(*.[a-c])*"));
    assert!(is_match("a.", "!(*.[a-c])*"));
    assert!(is_match("d.d", "!(*.[a-c])*"));
    assert!(is_match("e.e", "!(*.[a-c])*"));
    assert!(is_match("f.f", "!(*.[a-c])*"));
    assert!(!is_match("a.abcd", "!(*.[a-c])*"));
    assert!(is_match("a.a", "*!(.a|.b|.c)*"));
    assert!(is_match("a.b", "*!(.a|.b|.c)*"));
    assert!(is_match("a.c", "*!(.a|.b|.c)*"));
    assert!(is_match("a.c.d", "*!(.a|.b|.c)*"));
    assert!(is_match("c.c", "*!(.a|.b|.c)*"));
    assert!(is_match("a.", "*!(.a|.b|.c)*"));
    assert!(is_match("d.d", "*!(.a|.b|.c)*"));
    assert!(is_match("e.e", "*!(.a|.b|.c)*"));
    assert!(is_match("f.f", "*!(.a|.b|.c)*"));
    assert!(is_match("a.abcd", "*!(.a|.b|.c)*"));
    assert!(!is_match("a.a", "*.!(a|b|c)*"));
    assert!(!is_match("a.b", "*.!(a|b|c)*"));
    assert!(!is_match("a.c", "*.!(a|b|c)*"));
    assert!(is_match("a.c.d", "*.!(a|b|c)*"));
    assert!(!is_match("c.c", "*.!(a|b|c)*"));
    assert!(is_match("a.", "*.!(a|b|c)*"));
    assert!(is_match("d.d", "*.!(a|b|c)*"));
    assert!(is_match("e.e", "*.!(a|b|c)*"));
    assert!(is_match("f.f", "*.!(a|b|c)*"));
    assert!(!is_match("a.abcd", "*.!(a|b|c)*"));
}

#[test]
fn should_correctly_match_empty_parens() {
    assert!(!is_match("def", "@()ef"));
    assert!(is_match("ef", "@()ef"));
    assert!(!is_match("def", "()ef"));
    assert!(is_match("ef", "()ef"));
}

#[test]
fn should_match_escaped_parens() {
    assert!(is_match("a\\(b", "a\\\\\\(b"));
    assert!(is_match("a(b", "a(b"));
    assert!(is_match("a(b", "a\\(b"));
    assert!(!is_match("a((b", "a(b"));
    assert!(!is_match("a((((b", "a(b"));
    assert!(!is_match("ab", "a(b"));
    assert!(is_match("a(b", "a\\(b"));
    assert!(!is_match("a((b", "a\\(b"));
    assert!(!is_match("a((((b", "a\\(b"));
    assert!(!is_match("ab", "a\\(b"));
    assert!(is_match("a(b", "a(*b"));
    assert!(is_match("a(ab", "a\\(*b"));
    assert!(is_match("a((b", "a(*b"));
    assert!(is_match("a((((b", "a(*b"));
    assert!(!is_match("ab", "a(*b"));
}

#[test]
fn should_match_escaped_backslashes() {
    assert!(is_match("a(b", "a\\(b"));
    assert!(is_match("a((b", "a\\(\\(b"));
    assert!(is_match("a((((b", "a\\(\\(\\(\\(b"));
    assert!(!is_match("a(b", "a\\\\(b"));
    assert!(!is_match("a((b", "a\\\\(b"));
    assert!(!is_match("a((((b", "a\\\\(b"));
    assert!(!is_match("ab", "a\\\\(b"));
    assert!(!is_match("a/b", "a\\\\b"));
    assert!(!is_match("ab", "a\\\\b"));
}

#[test]
fn should_support_regex_characters() {
    assert_eq!(match_all(&["a\\b", "a/b", "ab"], "a/b"), ["a/b"]);
    assert_eq!(match_all(&["a/b", "ab"], "a/b"), ["a/b"]);
    assert_eq!(
        match_all(
            &[
                "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
                "abq", "axy zc", "axy", "axy.zc", "axyzc"
            ],
            "ab?bc"
        ),
        ["abbbc"]
    );
    assert_eq!(
        match_all(
            &[
                "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
                "abq", "axy zc", "axy", "axy.zc", "axyzc"
            ],
            "ab*c"
        ),
        ["abbbbc", "abbbc", "abbc", "abc"]
    );
    assert_eq!(
        match_all(
            &[
                "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
                "abq", "axy zc", "axy", "axy.zc", "axyzc"
            ],
            "a+(b)bc"
        ),
        ["abbbbc", "abbbc", "abbc"]
    );
    assert!(match_all(
        &[
            "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
            "abq", "axy zc", "axy", "axy.zc", "axyzc"
        ],
        "^abc$"
    )
    .is_empty());
    assert_eq!(
        match_all(
            &[
                "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
                "abq", "axy zc", "axy", "axy.zc", "axyzc"
            ],
            "a.c"
        ),
        ["a.c"]
    );
    assert_eq!(
        match_all(
            &[
                "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
                "abq", "axy zc", "axy", "axy.zc", "axyzc"
            ],
            "a.*c"
        ),
        ["a.c", "a.xy.zc", "a.zc"]
    );
    assert_eq!(
        match_all(
            &[
                "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
                "abq", "axy zc", "axy", "axy.zc", "axyzc"
            ],
            "a*c"
        ),
        [
            "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
            "axy zc", "axy.zc", "axyzc"
        ]
    );
    assert_eq!(
        match_all(
            &[
                "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
                "abq", "axy zc", "axy", "axy.zc", "axyzc"
            ],
            "a[\\w]+c"
        ),
        ["a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc", "axyzc"]
    );
    assert_eq!(
        match_all(
            &[
                "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
                "abq", "axy zc", "axy", "axy.zc", "axyzc"
            ],
            "a[\\W]+c"
        ),
        ["a c", "a.c"]
    );
    assert_eq!(
        match_all(
            &[
                "a c", "a.c", "a.xy.zc", "a.zc", "a123c", "a1c", "abbbbc", "abbbc", "abbc", "abc",
                "abq", "axy zc", "axy", "axy.zc", "axyzc"
            ],
            "a[\\d]+c"
        ),
        ["a123c", "a1c"]
    );
    assert_eq!(
        match_all(&["foo@#$%123ASD #$$%^&", "foo!@#$asdfl;", "123"], "[\\d]+"),
        ["123"]
    );
    assert_eq!(match_all(&["a123c", "abbbc"], "a[\\D]+c"), ["abbbc"]);
    assert_eq!(match_all(&["foo", " foo "], "(f|o)+\\b"), ["foo"]);
}
