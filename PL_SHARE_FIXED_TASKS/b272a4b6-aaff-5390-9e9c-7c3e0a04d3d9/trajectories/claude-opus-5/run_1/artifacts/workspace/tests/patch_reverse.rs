// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Reversing patches and converting their line endings.

mod support;

use jsdiff::js::value::Value;
use jsdiff::patch::apply::apply_patch;
use jsdiff::patch::create::{format_patch, format_patches, structured_patch, INCLUDE_HEADERS};
use jsdiff::patch::line_endings::{is_unix, is_win, unix_to_win, win_to_unix};
use jsdiff::patch::parse::parse_patch;
use jsdiff::patch::reverse::{reverse_patch, reverse_patches};
use support::{no_options, s};

fn formatted(patch: &jsdiff::patch::Patch) -> String {
    format_patch(patch, INCLUDE_HEADERS)
        .unwrap()
        .to_rust_string()
}

#[test]
fn reverses_a_patch() {
    let file1 = "line1\nline2\nline3\nline4\n";
    let file2 = "line1\nline2\nline5\nline4\n";
    let patch = structured_patch(
        Some(&s("file1")),
        Some(&s("file2")),
        &s(file1),
        &s(file2),
        &Value::Undefined,
        &Value::Undefined,
        &mut no_options(),
    )
    .unwrap()
    .unwrap();
    let reversed = reverse_patch(&patch);
    assert_eq!(
        formatted(&reversed),
        "===================================================================\n\
         --- file2\n\
         +++ file1\n\
         @@ -1,4 +1,4 @@\n line1\n line2\n+line3\n-line5\n line4\n"
    );
    assert_eq!(
        apply_patch(&s(file2), std::slice::from_ref(&reversed), &no_options())
            .unwrap()
            .map(|text| text.to_rust_string()),
        Some(file1.to_string())
    );
}

#[test]
fn reverses_an_array_of_patches_and_their_order() {
    let patches = parse_patch(&s(
        "Index: file1.txt\n--- file1.txt\n+++ file1.txt\n@@ -1,2 +1,3 @@\n alpha\n+beta\n gamma\n\
         Index: file2.txt\n--- file2.txt\n+++ file2.txt\n@@ -2,3 +2,3 @@\n two\n-three\n+THREE\n four\n",
    ))
    .unwrap();
    let reversed = reverse_patches(&patches);
    assert_eq!(
        format_patches(&reversed, INCLUDE_HEADERS)
            .unwrap()
            .to_rust_string(),
        "Index: file2.txt\n\
         ===================================================================\n\
         --- file2.txt\n+++ file2.txt\n@@ -2,3 +2,3 @@\n two\n+three\n-THREE\n four\n\
         \n\
         Index: file1.txt\n\
         ===================================================================\n\
         --- file1.txt\n+++ file1.txt\n@@ -1,3 +1,2 @@\n alpha\n-beta\n gamma\n"
    );
}

#[test]
fn reverses_a_rename_into_a_rename_in_the_other_direction() {
    let patches = parse_patch(&s(
        "diff --git a/old.txt b/new.txt\n\
         similarity index 85%\n\
         rename from old.txt\n\
         rename to new.txt\n\
         --- a/old.txt\n+++ b/new.txt\n@@ -1,3 +1,3 @@\n line1\n-line2\n+line2modified\n line3\n",
    ))
    .unwrap();
    assert_eq!(
        format_patches(&reverse_patches(&patches), INCLUDE_HEADERS)
            .unwrap()
            .to_rust_string(),
        "diff --git a/new.txt b/old.txt\n\
         rename from new.txt\n\
         rename to old.txt\n\
         --- a/new.txt\n+++ b/old.txt\n@@ -1,3 +1,3 @@\n line1\n+line2\n-line2modified\n line3\n"
    );
}

#[test]
fn reverses_a_copy_into_a_deletion() {
    let patches = parse_patch(&s(
        "diff --git a/original.txt b/copy.txt\n\
         copy from original.txt\n\
         copy to copy.txt\n\
         --- a/original.txt\n+++ b/copy.txt\n@@ -1,2 +1,2 @@\n line1\n-line2\n+line2modified\n",
    ))
    .unwrap();
    assert_eq!(
        format_patches(&reverse_patches(&patches), INCLUDE_HEADERS)
            .unwrap()
            .to_rust_string(),
        "diff --git a/copy.txt b/copy.txt\ndeleted file mode 100644\n"
    );
}

#[test]
fn converts_the_line_endings_of_a_patch() {
    let patches = parse_patch(&s(
        "Index: test\n--- test\theader1\n+++ test\theader2\n@@ -1,3 +1,4 @@\n line2\n line3\r\n\
         +line4\r\n line5\n",
    ))
    .unwrap();
    let win = unix_to_win(&patches[0]);
    assert_eq!(
        formatted(&win),
        "Index: test\n\
         ===================================================================\n\
         --- test\theader1\n+++ test\theader2\n@@ -1,3 +1,4 @@\n line2\r\n line3\r\n+line4\r\n \
         line5\r\n"
    );
    let unix = win_to_unix(&win);
    assert_eq!(
        formatted(&unix),
        "Index: test\n\
         ===================================================================\n\
         --- test\theader1\n+++ test\theader2\n@@ -1,3 +1,4 @@\n line2\n line3\n+line4\n line5\n"
    );
}

#[test]
fn does_not_add_a_carriage_return_to_a_line_without_a_newline_at_the_end_of_the_file() {
    let patches = parse_patch(&s(
        "--- test\n+++ test\n@@ -1,2 +1,3 @@\n line2\n line3\n+line4\n\
         \\ No newline at end of file\n",
    ))
    .unwrap();
    let win = unix_to_win(&patches[0]);
    assert_eq!(
        win.hunks()[0]
            .lines
            .iter()
            .map(|line| line.to_rust_string())
            .collect::<Vec<String>>(),
        [
            " line2\r",
            " line3\r",
            "+line4",
            "\\ No newline at end of file"
        ]
    );
}

#[test]
fn recognizes_which_line_endings_a_patch_uses() {
    let unix = parse_patch(&s("--- f\n+++ f\n@@ -1,2 +1,2 @@\n a\n-b\n+B\n")).unwrap();
    assert!(is_unix(&[&unix[0]]));
    assert!(!is_win(&[&unix[0]]));
    let win = parse_patch(&s("--- f\n+++ f\n@@ -1,2 +1,2 @@\r\n a\r\n-b\r\n+B\r\n")).unwrap();
    assert!(is_win(&[&win[0]]));
    assert!(!is_unix(&[&win[0]]));
}
