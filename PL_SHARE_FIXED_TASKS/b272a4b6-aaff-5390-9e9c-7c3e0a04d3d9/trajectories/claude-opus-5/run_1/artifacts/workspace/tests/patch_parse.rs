// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Parsing unified diff format.

mod support;

use jsdiff::patch::parse::parse_patch;
use jsdiff::patch::{Member, Patch, PatchKey};
use support::s;

fn parse(text: &str) -> Vec<Patch> {
    parse_patch(&s(text)).unwrap()
}

fn hunk_of(patch: &Patch, index: usize) -> (f64, f64, f64, f64, Vec<String>) {
    let hunk = &patch.hunks()[index];
    (
        hunk.old_start,
        hunk.old_lines,
        hunk.new_start,
        hunk.new_lines,
        hunk.lines
            .iter()
            .map(|line| line.to_rust_string())
            .collect(),
    )
}

fn name(patch: &Patch, key: PatchKey) -> Option<String> {
    patch.str(key).map(|text| text.to_rust_string())
}

#[test]
fn parses_basic_patches() {
    let patches = parse("@@ -1,3 +1,4 @@\n line2\n line3\n+line4\n line5");
    assert_eq!(patches.len(), 1);
    assert_eq!(
        hunk_of(&patches[0], 0),
        (
            1.0,
            3.0,
            1.0,
            4.0,
            vec![
                " line2".to_string(),
                " line3".to_string(),
                "+line4".to_string(),
                " line5".to_string()
            ]
        )
    );
    assert!(matches!(
        patches[0].get(PatchKey::OldFileName),
        Member::Undefined
    ));
}

#[test]
fn parses_single_line_hunks() {
    let patches = parse("@@ -1 +1 @@\n-line3\n+line4");
    assert_eq!(
        hunk_of(&patches[0], 0),
        (
            1.0,
            1.0,
            1.0,
            1.0,
            vec!["-line3".to_string(), "+line4".to_string()]
        )
    );
}

#[test]
fn parses_multiple_hunks() {
    let patches = parse(
        "@@ -1,3 +1,4 @@\n line2\n line3\n+line4\n line5\n@@ -4,3 +1,2 @@\n line2\n-line4\n line5",
    );
    assert_eq!(patches[0].hunks().len(), 2);
    assert_eq!(hunk_of(&patches[0], 1).0, 4.0);
}

#[test]
fn parses_file_headers_and_their_trailing_headers() {
    let patches = parse(
        "Index: test\n\
         ===================================================================\n\
         --- from\theader1\n\
         +++ to\theader2\n\
         @@ -1 +1 @@\n-a\n+b\n",
    );
    assert_eq!(name(&patches[0], PatchKey::Index), Some("test".to_string()));
    assert_eq!(
        name(&patches[0], PatchKey::OldFileName),
        Some("from".to_string())
    );
    assert_eq!(
        name(&patches[0], PatchKey::OldHeader),
        Some("header1".to_string())
    );
    assert_eq!(
        name(&patches[0], PatchKey::NewFileName),
        Some("to".to_string())
    );
    assert_eq!(
        name(&patches[0], PatchKey::NewHeader),
        Some("header2".to_string())
    );
}

#[test]
fn parses_the_header_format_used_by_mercurial() {
    let patches = parse(
        "diff -r 9117c6561b0b -r 273ce12ad8f1 .hgignore\n\
         --- a/.hgignore\n\
         +++ b/.hgignore\n\
         @@ -1 +1 @@\n-a\n+b\n",
    );
    assert_eq!(
        name(&patches[0], PatchKey::Index),
        Some(".hgignore".to_string())
    );
}

#[test]
fn parses_multiple_files() {
    let patches = parse(
        "Index: one\n--- one\n+++ one\n@@ -1 +1 @@\n-a\n+A\n\
         Index: two\n--- two\n+++ two\n@@ -1 +1 @@\n-b\n+B\n",
    );
    assert_eq!(patches.len(), 2);
    assert_eq!(name(&patches[1], PatchKey::Index), Some("two".to_string()));
}

#[test]
fn tolerates_unrecognized_content_between_and_after_hunks() {
    let patches =
        parse("--- a\n+++ b\n@@ -1 +1 @@\n-a\n+b\nOnly in dir: file\n\nsome trailing prose\n");
    assert_eq!(patches[0].hunks().len(), 1);
}

#[test]
fn notes_the_end_of_file_newline_markers() {
    let patches = parse("@@ -1,1 +1,1 @@\n-a\n\\ No newline at end of file\n+a\n");
    assert_eq!(
        hunk_of(&patches[0], 0).4,
        [
            "-a".to_string(),
            "\\ No newline at end of file".to_string(),
            "+a".to_string()
        ]
    );
}

#[test]
fn throws_if_the_file_headers_are_not_paired() {
    let error = parse_patch(&s("--- a\n@@ -1 +1 @@\n-a\n+b\n")).unwrap_err();
    assert_eq!(error.message, "Missing \"+++ ...\" file header for a");
    let error = parse_patch(&s("+++ b\n@@ -1 +1 @@\n-a\n+b\n")).unwrap_err();
    assert_eq!(error.message, "Missing \"--- ...\" file header for b");
}

#[test]
fn checks_the_line_counts_of_a_hunk() {
    parse("@@ -1 +1 @@");
    let error = parse_patch(&s("@@ -1 +1,4 @@")).unwrap_err();
    assert_eq!(
        error.message,
        "Added line count did not match for hunk at line 1"
    );
    let error = parse_patch(&s("@@ -1,4 +1 @@")).unwrap_err();
    assert_eq!(
        error.message,
        "Removed line count did not match for hunk at line 1"
    );
}

#[test]
fn reports_extra_hunk_body_lines() {
    let error = parse_patch(&s("@@ -1,1 +1,1 @@\n-a\n+b\n c\n")).unwrap_err();
    assert_eq!(
        error.message,
        "Hunk at line 1 has more lines than expected (expected 1 old lines and 1 new lines)"
    );
}

#[test]
fn reports_an_invalid_line_in_a_hunk() {
    let error = parse_patch(&s("@@ -1,1 +1,1 @@\n-a\nnonsense\n")).unwrap_err();
    assert_eq!(
        error.message,
        "Hunk at line 1 contained invalid line nonsense"
    );
}

#[test]
fn a_hunk_header_that_does_not_match_leaves_the_line_numbers_not_a_number() {
    let patches = parse("@@ xyz @@\n-a\n+b\n");
    let hunk = hunk_of(&patches[0], 0);
    assert!(hunk.0.is_nan());
    assert!(hunk.2.is_nan());
    assert_eq!(hunk.1, 1.0);
}

#[test]
fn parses_a_git_patch() {
    let patches = parse(
        "diff --git a/f b/f\n\
         index 123..456 100644\n\
         --- a/f\n+++ b/f\n@@ -1 +1 @@\n-a\n+b\n",
    );
    assert!(patches[0].truthy(PatchKey::IsGit));
    assert_eq!(
        name(&patches[0], PatchKey::OldFileName),
        Some("a/f".to_string())
    );
    assert_eq!(
        name(&patches[0], PatchKey::NewFileName),
        Some("b/f".to_string())
    );
}

#[test]
fn parses_git_extended_headers() {
    let patches = parse("diff --git a/x b/y\nsimilarity index 100%\nrename from x\nrename to y\n");
    assert!(patches[0].truthy(PatchKey::IsRename));
    assert_eq!(
        name(&patches[0], PatchKey::OldFileName),
        Some("a/x".to_string())
    );
    assert_eq!(
        name(&patches[0], PatchKey::NewFileName),
        Some("b/y".to_string())
    );

    let patches = parse("diff --git a/x b/x\nold mode 100644\nnew mode 100755\n");
    assert_eq!(
        name(&patches[0], PatchKey::OldMode),
        Some("100644".to_string())
    );
    assert_eq!(
        name(&patches[0], PatchKey::NewMode),
        Some("100755".to_string())
    );

    let patches = parse(
        "diff --git a/x b/x\nnew file mode 100644\n--- /dev/null\n+++ b/x\n@@ -0,0 +1 @@\n+a\n",
    );
    assert!(patches[0].truthy(PatchKey::IsCreate));
    assert_eq!(
        hunk_of(&patches[0], 0),
        (1.0, 0.0, 1.0, 1.0, vec!["+a".to_string()])
    );

    let patches = parse("diff --git a/x b/x\ndeleted file mode 100755\n");
    assert!(patches[0].truthy(PatchKey::IsDelete));
    assert_eq!(
        name(&patches[0], PatchKey::OldMode),
        Some("100755".to_string())
    );

    let patches = parse("diff --git a/x b/x\nindex 1..2 100644\nBinary files a/x and b/x differ\n");
    assert!(patches[0].truthy(PatchKey::IsBinary));

    let patches = parse("diff --git a/c b/d\ncopy from c\ncopy to d\n");
    assert!(patches[0].truthy(PatchKey::IsCopy));
}

#[test]
fn unquotes_c_style_quoted_file_names() {
    let patches = parse("--- \"a/f\\303\\251\\t\"\n+++ b\n@@ -1 +1 @@\n-a\n+b\n");
    assert_eq!(
        name(&patches[0], PatchKey::OldFileName),
        Some("a/f\u{e9}\t".to_string())
    );

    // Bytes that are not UTF-8 become the replacement character, and a byte order mark is dropped.
    let patches = parse("--- \"a/\\377\"\n+++ b\n@@ -1 +1 @@\n-a\n+b\n");
    assert_eq!(
        name(&patches[0], PatchKey::OldFileName),
        Some("a/\u{fffd}".to_string())
    );
    let patches = parse("--- \"a/\\357\\273\\277x\"\n+++ b\n@@ -1 +1 @@\n-a\n+b\n");
    assert_eq!(
        name(&patches[0], PatchKey::OldFileName),
        Some("a/x".to_string())
    );
}

#[test]
fn treats_vertical_tabs_and_unicode_line_separators_as_ordinary_characters() {
    let patches = parse("@@ -1,1 +1,1 @@\n-a\u{b}b\n+a\u{2028}b\n");
    assert_eq!(
        hunk_of(&patches[0], 0).4,
        ["-a\u{b}b".to_string(), "+a\u{2028}b".to_string()]
    );
}

#[test]
fn parses_an_empty_patch_into_one_patch_without_hunks() {
    let patches = parse("");
    assert_eq!(patches.len(), 1);
    assert!(patches[0].hunks().is_empty());
}
