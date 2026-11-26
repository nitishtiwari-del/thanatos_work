// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/qmarks.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_match_question_marks_with_question_marks() {
    assert_eq!(match_all(&["?", "??", "???"], "?"), ["?"]);
    assert_eq!(match_all(&["?", "??", "???"], "??"), ["??"]);
    assert_eq!(match_all(&["?", "??", "???"], "???"), ["???"]);
}

#[test]
fn should_match_question_marks_and_stars_with_question_marks_and_stars() {
    assert_eq!(match_all(&["?", "??", "???"], "?*"), ["?", "??", "???"]);
    assert_eq!(match_all(&["?", "??", "???"], "*?"), ["?", "??", "???"]);
    assert_eq!(match_all(&["?", "??", "???"], "?*?"), ["??", "???"]);
    assert_eq!(
        match_all(&["?*", "?*?", "?*?*?"], "?*"),
        ["?*", "?*?", "?*?*?"]
    );
    assert_eq!(
        match_all(&["?*", "?*?", "?*?*?"], "*?"),
        ["?*", "?*?", "?*?*?"]
    );
    assert_eq!(
        match_all(&["?*", "?*?", "?*?*?"], "?*?"),
        ["?*", "?*?", "?*?*?"]
    );
}

#[test]
fn should_support_consecutive_stars_and_question_marks() {
    assert_eq!(match_all(&["aaa", "aac", "abc"], "a*?c"), ["aac", "abc"]);
    assert_eq!(match_all(&["abc", "abb", "acc"], "a**?c"), ["abc", "acc"]);
    assert_eq!(
        match_all(&["abc", "aaaabbbbbbccccc"], "a*****?c"),
        ["abc", "aaaabbbbbbccccc"]
    );
    assert_eq!(
        match_all(&["a", "ab", "abc", "abcd"], "*****?"),
        ["a", "ab", "abc", "abcd"]
    );
    assert_eq!(
        match_all(&["a", "ab", "abc", "abcd"], "*****??"),
        ["ab", "abc", "abcd"]
    );
    assert_eq!(
        match_all(&["a", "ab", "abc", "abcd"], "?*****??"),
        ["abc", "abcd"]
    );
    assert_eq!(match_all(&["abc", "abb", "zzz"], "?*****?c"), ["abc"]);
    assert_eq!(
        match_all(&["abc", "bbb", "zzz"], "?***?****?"),
        ["abc", "bbb", "zzz"]
    );
    assert_eq!(match_all(&["abc", "bbb", "zzz"], "?***?****c"), ["abc"]);
    assert_eq!(match_all(&["abc"], "*******?"), ["abc"]);
    assert_eq!(match_all(&["abc"], "*******c"), ["abc"]);
    assert_eq!(match_all(&["abc"], "?***?****"), ["abc"]);
    assert_eq!(
        match_all(&["abcdecdhjk"], "a****c**?**??*****"),
        ["abcdecdhjk"]
    );
    assert_eq!(
        match_all(&["abcdecdhjk"], "a**?**cd**?**??***k"),
        ["abcdecdhjk"]
    );
    assert_eq!(
        match_all(&["abcdecdhjk"], "a**?**cd**?**??***k**"),
        ["abcdecdhjk"]
    );
    assert_eq!(
        match_all(&["abcdecdhjk"], "a**?**cd**?**??k"),
        ["abcdecdhjk"]
    );
    assert_eq!(
        match_all(&["abcdecdhjk"], "a**?**cd**?**??k***"),
        ["abcdecdhjk"]
    );
    assert_eq!(match_all(&["abcdecdhjk"], "a*cd**?**??k"), ["abcdecdhjk"]);
}

#[test]
fn should_match_backslashes_with_question_marks_when_not_on_windows() {
    assert!(!is_match("aaa\\\\bbb", "aaa?bbb"));
    assert!(is_match("aaa\\\\bbb", "aaa??bbb"));
    assert!(is_match("aaa\\bbb", "aaa?bbb"));
}

#[test]
fn should_match_one_character_per_question_mark() {
    assert_eq!(match_all(&["a", "aa", "ab", "aaa", "abcdefg"], "?"), ["a"]);
    assert_eq!(
        match_all(&["a", "aa", "ab", "aaa", "abcdefg"], "??"),
        ["aa", "ab"]
    );
    assert_eq!(
        match_all(&["a", "aa", "ab", "aaa", "abcdefg"], "???"),
        ["aaa"]
    );
    assert!(match_all(&["a/", "/a/", "/a/b/", "/a/b/c/", "/a/b/c/d/"], "??").is_empty());
    assert_eq!(match_all(&["a/b/c.md"], "a/?/c.md"), ["a/b/c.md"]);
    assert!(match_all(&["a/bb/c.md"], "a/?/c.md").is_empty());
    assert_eq!(match_all(&["a/bb/c.md"], "a/??/c.md"), ["a/bb/c.md"]);
    assert!(match_all(&["a/bbb/c.md"], "a/??/c.md").is_empty());
    assert_eq!(match_all(&["a/bbb/c.md"], "a/???/c.md"), ["a/bbb/c.md"]);
    assert_eq!(match_all(&["a/bbbb/c.md"], "a/????/c.md"), ["a/bbbb/c.md"]);
}

#[test]
fn should_not_match_slashes_question_marks() {
    assert_eq!(
        match_all(
            &["//", "a/", "/a", "/a/", "aa", "/aa", "a/a", "aaa", "/aaa"],
            "/?"
        ),
        ["/a"]
    );
    assert_eq!(
        match_all(
            &["//", "a/", "/a", "/a/", "aa", "/aa", "a/a", "aaa", "/aaa"],
            "/??"
        ),
        ["/aa"]
    );
    assert_eq!(
        match_all(
            &["//", "a/", "/a", "/a/", "aa", "/aa", "a/a", "aaa", "/aaa"],
            "/???"
        ),
        ["/aaa"]
    );
    assert_eq!(
        match_all(
            &["//", "a/", "/a", "/a/", "aa", "/aa", "a/a", "aaa", "/aaa"],
            "/?/"
        ),
        ["/a/"]
    );
    assert_eq!(
        match_all(
            &["//", "a/", "/a", "/a/", "aa", "/aa", "a/a", "aaa", "/aaa"],
            "??"
        ),
        ["aa"]
    );
    assert_eq!(
        match_all(
            &["//", "a/", "/a", "/a/", "aa", "/aa", "a/a", "aaa", "/aaa"],
            "?/?"
        ),
        ["a/a"]
    );
    assert_eq!(
        match_all(
            &["//", "a/", "/a", "/a/", "aa", "/aa", "a/a", "aaa", "/aaa"],
            "???"
        ),
        ["aaa"]
    );
    assert_eq!(
        match_all(
            &["//", "a/", "/a", "/a/", "aa", "/aa", "a/a", "aaa", "/aaa"],
            "a?a"
        ),
        ["aaa"]
    );
    assert_eq!(
        match_all(
            &["//", "a/", "/a", "/a/", "aa", "/aa", "a/a", "aaa", "/aaa"],
            "aa?"
        ),
        ["aaa"]
    );
    assert_eq!(
        match_all(
            &["//", "a/", "/a", "/a/", "aa", "/aa", "a/a", "aaa", "/aaa"],
            "?aa"
        ),
        ["aaa"]
    );
}

#[test]
fn should_support_question_marks_and_stars_between_slashes() {
    assert_eq!(
        match_all(&["a/b.bb/c/d/efgh.ijk/e"], "a/*/?/**/e"),
        ["a/b.bb/c/d/efgh.ijk/e"]
    );
    assert!(match_all(&["a/b/c/d/e"], "a/?/c/?/*/e").is_empty());
    assert_eq!(match_all(&["a/b/c/d/e/e"], "a/?/c/?/*/e"), ["a/b/c/d/e/e"]);
    assert_eq!(
        match_all(&["a/b/c/d/efgh.ijk/e"], "a/*/?/**/e"),
        ["a/b/c/d/efgh.ijk/e"]
    );
    assert_eq!(
        match_all(&["a/b/c/d/efghijk/e"], "a/*/?/**/e"),
        ["a/b/c/d/efghijk/e"]
    );
    assert_eq!(
        match_all(&["a/b/c/d/efghijk/e"], "a/?/**/e"),
        ["a/b/c/d/efghijk/e"]
    );
    assert_eq!(
        match_all(&["a/b/c/d/efghijk/e"], "a/?/c/?/*/e"),
        ["a/b/c/d/efghijk/e"]
    );
    assert!(match_all(&["a/bb/e"], "a/?/**/e").is_empty());
    assert!(match_all(&["a/bb/e"], "a/?/e").is_empty());
    assert_eq!(
        match_all(&["a/bbb/c/d/efgh.ijk/e"], "a/*/?/**/e"),
        ["a/bbb/c/d/efgh.ijk/e"]
    );
}

#[test]
fn should_match_no_more_than_one_character_between_slashes() {
    assert_eq!(
        match_all(
            &["a/a", "a/a/a", "a/aa/a", "a/aaa/a", "a/aaaa/a", "a/aaaaa/a"],
            "?/?"
        ),
        ["a/a"]
    );
    assert_eq!(
        match_all(
            &["a/a", "a/a/a", "a/aa/a", "a/aaa/a", "a/aaaa/a", "a/aaaaa/a"],
            "?/???/?"
        ),
        ["a/aaa/a"]
    );
    assert_eq!(
        match_all(
            &["a/a", "a/a/a", "a/aa/a", "a/aaa/a", "a/aaaa/a", "a/aaaaa/a"],
            "?/????/?"
        ),
        ["a/aaaa/a"]
    );
    assert_eq!(
        match_all(
            &["a/a", "a/a/a", "a/aa/a", "a/aaa/a", "a/aaaa/a", "a/aaaaa/a"],
            "?/?????/?"
        ),
        ["a/aaaaa/a"]
    );
    assert_eq!(
        match_all(
            &["a/a", "a/a/a", "a/aa/a", "a/aaa/a", "a/aaaa/a", "a/aaaaa/a"],
            "a/?"
        ),
        ["a/a"]
    );
    assert_eq!(
        match_all(
            &["a/a", "a/a/a", "a/aa/a", "a/aaa/a", "a/aaaa/a", "a/aaaaa/a"],
            "a/?/a"
        ),
        ["a/a/a"]
    );
    assert_eq!(
        match_all(
            &["a/a", "a/a/a", "a/aa/a", "a/aaa/a", "a/aaaa/a", "a/aaaaa/a"],
            "a/??/a"
        ),
        ["a/aa/a"]
    );
    assert_eq!(
        match_all(
            &["a/a", "a/a/a", "a/aa/a", "a/aaa/a", "a/aaaa/a", "a/aaaaa/a"],
            "a/???/a"
        ),
        ["a/aaa/a"]
    );
    assert_eq!(
        match_all(
            &["a/a", "a/a/a", "a/aa/a", "a/aaa/a", "a/aaaa/a", "a/aaaaa/a"],
            "a/????/a"
        ),
        ["a/aaaa/a"]
    );
    assert_eq!(
        match_all(
            &["a/a", "a/a/a", "a/aa/a", "a/aaa/a", "a/aaaa/a", "a/aaaaa/a"],
            "a/????a/a"
        ),
        ["a/aaaaa/a"]
    );
}

#[test]
fn should_not_match_non_leading_dots_with_question_marks() {
    assert_eq!(
        match_all(
            &[".", ".a", "a", "aa", "a.a", "aa.a", "aaa", "aaa.a", "aaaa.a", "aaaaa"],
            "?"
        ),
        ["a"]
    );
    assert_eq!(
        match_all(
            &[".", ".a", "a", "aa", "a.a", "aa.a", "aaa", "aaa.a", "aaaa.a", "aaaaa"],
            ".?"
        ),
        [".a"]
    );
    assert_eq!(
        match_all(
            &[".", ".a", "a", "aa", "a.a", "aa.a", "aaa", "aaa.a", "aaaa.a", "aaaaa"],
            "?a"
        ),
        ["aa"]
    );
    assert_eq!(
        match_all(
            &[".", ".a", "a", "aa", "a.a", "aa.a", "aaa", "aaa.a", "aaaa.a", "aaaaa"],
            "??"
        ),
        ["aa"]
    );
    assert_eq!(
        match_all(
            &[".", ".a", "a", "aa", "a.a", "aa.a", "aaa", "aaa.a", "aaaa.a", "aaaaa"],
            "?a?"
        ),
        ["aaa"]
    );
    assert_eq!(
        match_all(
            &[".", ".a", "a", "aa", "a.a", "aa.a", "aaa", "aaa.a", "aaaa.a", "aaaaa"],
            "aaa?a"
        ),
        ["aaa.a", "aaaaa"]
    );
    assert_eq!(
        match_all(
            &[".", ".a", "a", "aa", "a.a", "aa.a", "aaa", "aaa.a", "aaaa.a", "aaaaa"],
            "a?a?a"
        ),
        ["aaa.a", "aaaaa"]
    );
    assert_eq!(
        match_all(
            &[".", ".a", "a", "aa", "a.a", "aa.a", "aaa", "aaa.a", "aaaa.a", "aaaaa"],
            "a???a"
        ),
        ["aaa.a", "aaaaa"]
    );
    assert_eq!(
        match_all(
            &[".", ".a", "a", "aa", "a.a", "aa.a", "aaa", "aaa.a", "aaaa.a", "aaaaa"],
            "a?????"
        ),
        ["aaaa.a"]
    );
}

#[test]
fn should_match_non_leading_dots_with_question_marks_when_options_dot_is() {
    assert_eq!(
        match_all_with(
            &[".", ".a", "a", "aa", "a.a", "aa.a", ".aa", "aaa.a", "aaaa.a", "aaaaa"],
            "?",
            r#"{"dot":true}"#
        ),
        [".", "a"]
    );
    assert_eq!(
        match_all_with(
            &[".", ".a", "a", "aa", "a.a", "aa.a", ".aa", "aaa.a", "aaaa.a", "aaaaa"],
            ".?",
            r#"{"dot":true}"#
        ),
        [".a"]
    );
    assert_eq!(
        match_all_with(
            &[".", ".a", "a", "aa", "a.a", "aa.a", ".aa", "aaa.a", "aaaa.a", "aaaaa"],
            "?a",
            r#"{"dot":true}"#
        ),
        [".a", "aa"]
    );
    assert_eq!(
        match_all_with(
            &[".", ".a", "a", "aa", "a.a", "aa.a", ".aa", "aaa.a", "aaaa.a", "aaaaa"],
            "??",
            r#"{"dot":true}"#
        ),
        [".a", "aa"]
    );
    assert_eq!(
        match_all_with(
            &[".", ".a", "a", "aa", "a.a", "aa.a", ".aa", "aaa.a", "aaaa.a", "aaaaa"],
            "?a?",
            r#"{"dot":true}"#
        ),
        [".aa"]
    );
}
