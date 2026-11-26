// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Ported from test/options.js of the JavaScript library.

mod support;

use support::*;

#[test]
fn should_match_the_basename_of_file_paths_when_options_matchbase_is_true() {
    assert!(match_all_with(&["a/b/c/d.md"], "*.md", r#"{"windows":true}"#).is_empty());
    assert!(match_all_with(&["a/b/c/foo.md"], "*.md", r#"{"windows":true}"#).is_empty());
    assert_eq!(
        match_all_with(
            &["ab", "acb", "acb/", "acb/d/e", "x/y/acb", "x/y/acb/d"],
            "a?b",
            r#"{"windows":true}"#
        ),
        ["acb"]
    );
    assert_eq!(
        match_all_with(
            &["a/b/c/d.md"],
            "*.md",
            r#"{"matchBase":true,"windows":true}"#
        ),
        ["a/b/c/d.md"]
    );
    assert_eq!(
        match_all_with(
            &["a/b/c/foo.md"],
            "*.md",
            r#"{"matchBase":true,"windows":true}"#
        ),
        ["a/b/c/foo.md"]
    );
    assert_eq!(
        match_all_with(
            &["x/y/acb", "acb/", "acb/d/e", "x/y/acb/d"],
            "a?b",
            r#"{"matchBase":true,"windows":true}"#
        ),
        ["x/y/acb", "acb/"]
    );
}

#[test]
fn should_work_with_negation_patterns() {
    assert!(is_match_with(
        "./x/y.js",
        "*.js",
        r#"{"matchBase":true,"windows":true}"#
    ));
    assert!(!is_match_with(
        "./x/y.js",
        "!*.js",
        r#"{"matchBase":true,"windows":true}"#
    ));
    assert!(is_match_with(
        "./x/y.js",
        "**/*.js",
        r#"{"matchBase":true,"windows":true}"#
    ));
    assert!(!is_match_with(
        "./x/y.js",
        "!**/*.js",
        r#"{"matchBase":true,"windows":true}"#
    ));
}

#[test]
fn should_split_the_basename_on_backslashes_when_the_windows_option_is_en() {
    assert!(is_match_with(
        "foo\\bar.js",
        "bar.js",
        r#"{"basename":true,"windows":true}"#
    ));
    assert!(is_match_with(
        "a\\b\\c\\d.md",
        "*.md",
        r#"{"matchBase":true,"windows":true}"#
    ));
    assert!(is_match_with(
        "x\\y\\acb",
        "a?b",
        r#"{"matchBase":true,"windows":true}"#
    ));
    assert!(!is_match_with(
        "x\\y\\acb",
        "a?z",
        r#"{"matchBase":true,"windows":true}"#
    ));
    assert!(is_match_with(
        "a/b\\c.js",
        "*.js",
        r#"{"matchBase":true,"windows":true}"#
    ));
}

#[test]
fn should_be_case_sensitive_by_default() {
    assert!(match_all_with(&["a/b/d/e.md"], "a/b/D/*.md", r#"{"windows":true}"#).is_empty());
    assert!(match_all_with(&["a/b/c/e.md"], "A/b/*/E.md", r#"{"windows":true}"#).is_empty());
    assert!(match_all_with(&["a/b/c/e.md"], "A/b/C/*.MD", r#"{"windows":true}"#).is_empty());
}

#[test]
fn should_not_be_case_sensitive_when_i_is_set_on_options_flags() {
    assert_eq!(
        match_all_with(
            &["a/b/d/e.md"],
            "a/b/D/*.md",
            r#"{"flags":"i","windows":true}"#
        ),
        ["a/b/d/e.md"]
    );
    assert_eq!(
        match_all_with(
            &["a/b/c/e.md"],
            "A/b/*/E.md",
            r#"{"flags":"i","windows":true}"#
        ),
        ["a/b/c/e.md"]
    );
    assert_eq!(
        match_all_with(
            &["a/b/c/e.md"],
            "A/b/C/*.MD",
            r#"{"flags":"i","windows":true}"#
        ),
        ["a/b/c/e.md"]
    );
}

#[test]
fn should_not_be_case_sensitive_when_options_nocase_is_true() {
    assert_eq!(
        match_all_with(
            &["a/b/c/e.md"],
            "A/b/*/E.md",
            r#"{"nocase":true,"windows":true}"#
        ),
        ["a/b/c/e.md"]
    );
    assert_eq!(
        match_all_with(
            &["a/b/c/e.md"],
            "A/b/C/*.MD",
            r#"{"nocase":true,"windows":true}"#
        ),
        ["a/b/c/e.md"]
    );
    assert_eq!(
        match_all_with(
            &["a/b/c/e.md"],
            "A/b/C/*.md",
            r#"{"nocase":true,"windows":true}"#
        ),
        ["a/b/c/e.md"]
    );
    assert_eq!(
        match_all_with(
            &["a/b/d/e.md"],
            "a/b/D/*.md",
            r#"{"nocase":true,"windows":true}"#
        ),
        ["a/b/d/e.md"]
    );
}

#[test]
fn should_not_double_set_i_when_both_nocase_and_the_i_flag_are_set() {
    assert_eq!(
        match_all_with(
            &["a/b/d/e.md"],
            "a/b/D/*.md",
            r#"{"nocase":true,"flags":"i","windows":true}"#
        ),
        ["a/b/d/e.md"]
    );
    assert_eq!(
        match_all_with(
            &["a/b/c/e.md"],
            "A/b/*/E.md",
            r#"{"nocase":true,"flags":"i","windows":true}"#
        ),
        ["a/b/c/e.md"]
    );
    assert_eq!(
        match_all_with(
            &["a/b/c/e.md"],
            "A/b/C/*.MD",
            r#"{"nocase":true,"flags":"i","windows":true}"#
        ),
        ["a/b/c/e.md"]
    );
}

#[test]
fn should_match_literal_parens_when_noextglob_is_true_issue_116() {
    assert!(is_match_with(
        "a/(dir)",
        "a/(dir)",
        r#"{"noextglob":true,"windows":true}"#
    ));
}

#[test]
fn should_not_match_extglobs_when_noextglob_is_true() {
    assert!(!is_match_with(
        "ax",
        "?(a*|b)",
        r#"{"noextglob":true,"windows":true}"#
    ));
    assert_eq!(
        match_all_with(
            &["a.j.js", "a.md.js"],
            "*.*(j).js",
            r#"{"noextglob":true,"windows":true}"#
        ),
        ["a.j.js"]
    );
    assert_eq!(
        match_all_with(
            &["a/z", "a/b", "a/!(z)"],
            "a/!(z)",
            r#"{"noextglob":true,"windows":true}"#
        ),
        ["a/!(z)"]
    );
    assert!(match_all_with(
        &["a/z", "a/b"],
        "a/!(z)",
        r#"{"noextglob":true,"windows":true}"#
    )
    .is_empty());
    assert!(match_all_with(
        &["c/a/v"],
        "c/!(z)/v",
        r#"{"noextglob":true,"windows":true}"#
    )
    .is_empty());
    assert!(match_all_with(
        &["c/z/v", "c/a/v"],
        "c/!(z)/v",
        r#"{"noextglob":true,"windows":true}"#
    )
    .is_empty());
    assert!(match_all_with(
        &["c/z/v", "c/a/v"],
        "c/@(z)/v",
        r#"{"noextglob":true,"windows":true}"#
    )
    .is_empty());
    assert!(match_all_with(
        &["c/z/v", "c/a/v"],
        "c/+(z)/v",
        r#"{"noextglob":true,"windows":true}"#
    )
    .is_empty());
    assert_eq!(
        match_all_with(
            &["c/z/v", "c/a/v"],
            "c/*(z)/v",
            r#"{"noextglob":true,"windows":true}"#
        ),
        ["c/z/v"]
    );
    assert_eq!(
        match_all_with(
            &["c/z/v", "z", "zf", "fz"],
            "?(z)",
            r#"{"noextglob":true,"windows":true}"#
        ),
        ["fz"]
    );
    assert!(match_all_with(
        &["c/z/v", "z", "zf", "fz"],
        "+(z)",
        r#"{"noextglob":true,"windows":true}"#
    )
    .is_empty());
    assert_eq!(
        match_all_with(
            &["c/z/v", "z", "zf", "fz"],
            "*(z)",
            r#"{"noextglob":true,"windows":true}"#
        ),
        ["z", "fz"]
    );
    assert!(match_all_with(
        &["cz", "abz", "az"],
        "a@(z)",
        r#"{"noextglob":true,"windows":true}"#
    )
    .is_empty());
    assert!(match_all_with(
        &["cz", "abz", "az"],
        "a*@(z)",
        r#"{"noextglob":true,"windows":true}"#
    )
    .is_empty());
    assert!(match_all_with(
        &["cz", "abz", "az"],
        "a!(z)",
        r#"{"noextglob":true,"windows":true}"#
    )
    .is_empty());
    assert_eq!(
        match_all_with(
            &["cz", "abz", "az", "azz"],
            "a?(z)",
            r#"{"noextglob":true,"windows":true}"#
        ),
        ["abz", "azz"]
    );
    assert_eq!(
        match_all_with(
            &["cz", "abz", "az", "azz", "a+z"],
            "a+(z)",
            r#"{"noextglob":true,"windows":true}"#
        ),
        ["a+z"]
    );
    assert_eq!(
        match_all_with(
            &["cz", "abz", "az"],
            "a*(z)",
            r#"{"noextglob":true,"windows":true}"#
        ),
        ["abz", "az"]
    );
    assert_eq!(
        match_all_with(
            &["cz", "abz", "az"],
            "a**(z)",
            r#"{"noextglob":true,"windows":true}"#
        ),
        ["abz", "az"]
    );
    assert!(match_all_with(
        &["cz", "abz", "az"],
        "a*!(z)",
        r#"{"noextglob":true,"windows":true}"#
    )
    .is_empty());
}

#[test]
fn should_remove_backslashes_in_glob_patterns() {
    assert_eq!(
        match_all_with(
            &["abc", "/a/b/c", "\\a\\b\\c"],
            "\\a\\b\\c",
            r#"{"windows":true}"#
        ),
        ["/a/b/c"]
    );
    assert_eq!(
        match_all_with(
            &["abc", "/a/b/c", "\\a\\b\\c"],
            "\\a\\b\\c",
            r#"{"unescape":true,"windows":true}"#
        ),
        ["abc", "/a/b/c"]
    );
    assert_eq!(
        match_all_with(
            &["abc", "/a/b/c", "\\a\\b\\c"],
            "\\a\\b\\c",
            r#"{"unescape":false,"windows":true}"#
        ),
        ["/a/b/c"]
    );
}

#[test]
fn should_support_the_nonegate_option() {
    assert_eq!(
        match_all_with(
            &["a/a/a", "a/b/a", "b/b/a", "c/c/a", "c/c/b"],
            "!**/a",
            r#"{"windows":true}"#
        ),
        ["c/c/b"]
    );
    assert_eq!(
        match_all_with(
            &["a.md", "!a.md", "a.txt"],
            "!*.md",
            r#"{"nonegate":true,"windows":true}"#
        ),
        ["!a.md"]
    );
    assert_eq!(
        match_all_with(
            &["!a/a/a", "!a/a", "a/b/a", "b/b/a", "!c/c/a", "!c/a"],
            "!**/a",
            r#"{"nonegate":true,"windows":true}"#
        ),
        ["!a/a", "!c/a"]
    );
    assert_eq!(
        match_all_with(
            &["!*.md", ".dotfile.txt", "a/b/.dotfile"],
            "!*.md",
            r#"{"nonegate":true,"windows":true}"#
        ),
        ["!*.md"]
    );
}

#[test]
fn should_windows_file_paths_by_default() {
    assert_eq!(
        match_all_with(&["a\\b\\c.md"], "**/*.md", r#"{"windows":true}"#),
        ["a/b/c.md"]
    );
    assert_eq!(
        match_all_with(&["a\\b\\c.md"], "**/*.md", r#"{"windows":false}"#),
        ["a\\b\\c.md"]
    );
}

#[test]
fn should_windows_absolute_paths() {
    assert_eq!(
        match_all_with(&["E:\\a\\b\\c.md"], "E:/**/*.md", r#"{"windows":true}"#),
        ["E:/a/b/c.md"]
    );
    assert!(match_all_with(&["E:\\a\\b\\c.md"], "E:/**/*.md", r#"{"windows":false}"#).is_empty());
}

#[test]
fn should_convert_file_paths_to_posix_slashes() {
    assert_eq!(
        match_all_with(&["a\\b\\c.md"], "**/*.md", r#"{"windows":true}"#),
        ["a/b/c.md"]
    );
    assert_eq!(
        match_all_with(&["a\\b\\c.md"], "**/*.md", r#"{"windows":false}"#),
        ["a\\b\\c.md"]
    );
}

#[test]
fn should_convert_absolute_paths_to_posix_slashes() {
    assert_eq!(
        match_all_with(&["E:\\a\\b\\c.md"], "E:/**/*.md", r#"{"windows":true}"#),
        ["E:/a/b/c.md"]
    );
    assert!(match_all_with(&["E:\\a\\b\\c.md"], "E:/**/*.md", r#"{"windows":false}"#).is_empty());
}
