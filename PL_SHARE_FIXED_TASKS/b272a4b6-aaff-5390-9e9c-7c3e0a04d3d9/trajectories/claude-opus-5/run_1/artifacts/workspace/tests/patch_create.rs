// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Creating structured patches and formatting them as unified diff text.

mod support;

use jsdiff::js::value::Value;
use jsdiff::options::Options;
use jsdiff::patch::create::{
    create_patch, create_two_files_patch, format_patch, format_patches, structured_patch,
    FILE_HEADERS_ONLY, INCLUDE_HEADERS, OMIT_HEADERS,
};
use jsdiff::patch::parse::parse_patch;
use jsdiff::patch::{Hunk, Member, Patch, PatchKey};
use support::{no_options, options, s};

fn patch_text(file_name: &str, old: &str, new: &str, options: &mut Options) -> String {
    create_patch(
        Some(&s(file_name)),
        &s(old),
        &s(new),
        &Value::Undefined,
        &Value::Undefined,
        options,
    )
    .unwrap()
    .unwrap()
    .to_rust_string()
}

fn patch_text_with_headers(
    file_name: &str,
    old: &str,
    new: &str,
    old_header: &str,
    new_header: &str,
) -> String {
    create_patch(
        Some(&s(file_name)),
        &s(old),
        &s(new),
        &Value::string(old_header),
        &Value::string(new_header),
        &mut no_options(),
    )
    .unwrap()
    .unwrap()
    .to_rust_string()
}

#[test]
fn handles_files_with_the_last_line_changed() {
    assert_eq!(
        patch_text_with_headers(
            "test",
            "line2\nline3\nline5\n",
            "line2\nline3\nline4\nline5\n",
            "header1",
            "header2"
        ),
        "Index: test\n\
         ===================================================================\n\
         --- test\theader1\n\
         +++ test\theader2\n\
         @@ -1,3 +1,4 @@\n \
         line2\n \
         line3\n\
         +line4\n \
         line5\n"
    );
    assert_eq!(
        patch_text_with_headers(
            "test",
            "line1\nline2\nline3\nline4\n",
            "line1\nline2\nline3\nline44\n",
            "header1",
            "header2"
        ),
        "Index: test\n\
         ===================================================================\n\
         --- test\theader1\n\
         +++ test\theader2\n\
         @@ -1,4 +1,4 @@\n \
         line1\n \
         line2\n \
         line3\n\
         -line4\n\
         +line44\n"
    );
}

#[test]
fn notes_a_missing_newline_at_the_end_of_the_new_file() {
    assert_eq!(
        patch_text_with_headers(
            "test",
            "line1\nline2\nline3\nline4\n",
            "line1\nline2\nline3\nline4",
            "header1",
            "header2"
        ),
        "Index: test\n\
         ===================================================================\n\
         --- test\theader1\n\
         +++ test\theader2\n\
         @@ -1,4 +1,4 @@\n \
         line1\n \
         line2\n \
         line3\n\
         -line4\n\
         +line4\n\
         \\ No newline at end of file\n"
    );
}

#[test]
fn notes_a_missing_newline_at_the_end_of_the_old_file() {
    assert_eq!(
        patch_text_with_headers(
            "test",
            "line1\nline2\nline3\nline4",
            "line1\nline2\nline3\nline4\n",
            "header1",
            "header2"
        ),
        "Index: test\n\
         ===================================================================\n\
         --- test\theader1\n\
         +++ test\theader2\n\
         @@ -1,4 +1,4 @@\n \
         line1\n \
         line2\n \
         line3\n\
         -line4\n\
         \\ No newline at end of file\n\
         +line4\n"
    );
}

#[test]
fn writes_only_headers_for_identical_files() {
    assert_eq!(
        patch_text_with_headers("test", "line1\nline2\n", "line1\nline2\n", "old", "new"),
        "Index: test\n\
         ===================================================================\n\
         --- test\told\n\
         +++ test\tnew\n"
    );
}

#[test]
fn context_option_decides_how_many_lines_of_context_a_hunk_has() {
    let old = "a\nb\nc\nd\ne\nf\ng\nh\n";
    let new = "a\nb\nc\nd\nE\nf\ng\nh\n";
    assert_eq!(
        patch_text(
            "f",
            old,
            new,
            &mut options(&[("context", Value::Number(0.0))])
        ),
        "Index: f\n\
         ===================================================================\n\
         --- f\n\
         +++ f\n\
         @@ -5,1 +5,1 @@\n\
         -e\n\
         +E\n"
    );
    assert_eq!(
        patch_text(
            "f",
            old,
            new,
            &mut options(&[("context", Value::Number(1.0))])
        ),
        "Index: f\n\
         ===================================================================\n\
         --- f\n\
         +++ f\n\
         @@ -4,3 +4,3 @@\n \
         d\n\
         -e\n\
         +E\n \
         f\n"
    );
    // The option is converted with `ToNumber`, and the hunk line counts are JavaScript numbers.
    assert_eq!(
        patch_text(
            "f",
            old,
            new,
            &mut options(&[("context", Value::string("1"))])
        ),
        patch_text(
            "f",
            old,
            new,
            &mut options(&[("context", Value::Number(1.0))])
        )
    );
    assert!(patch_text(
        "f",
        old,
        new,
        &mut options(&[("context", Value::string("x"))])
    )
    .contains("@@ -5,NaN +5,NaN @@"));
}

#[test]
fn newline_is_token_is_rejected_by_patch_creation() {
    let error = structured_patch(
        None,
        None,
        &s("a\n"),
        &s("b\n"),
        &Value::Undefined,
        &Value::Undefined,
        &mut options(&[("newlineIsToken", Value::Bool(true))]),
    )
    .unwrap_err();
    assert_eq!(
        error.message,
        "newlineIsToken may not be used with patch-generation functions, only with diffing functions"
    );
}

#[test]
fn max_edit_length_gives_up_on_the_patch() {
    let patch = create_two_files_patch(
        Some(&s("old")),
        Some(&s("new")),
        &s("a\nb\nc\n"),
        &s("x\ny\nz\n"),
        &Value::Undefined,
        &Value::Undefined,
        &mut options(&[("maxEditLength", Value::Number(1.0))]),
    )
    .unwrap();
    assert!(patch.is_none());
}

#[test]
fn structured_patch_leaves_the_headers_undefined_when_they_are_not_given() {
    let patch = structured_patch(
        Some(&s("old")),
        Some(&s("new")),
        &s("a\n"),
        &s("b\n"),
        &Value::Undefined,
        &Value::Undefined,
        &mut no_options(),
    )
    .unwrap()
    .unwrap();
    assert!(matches!(patch.get(PatchKey::OldHeader), Member::Undefined));
    assert_eq!(patch.str(PatchKey::OldFileName), Some(&s("old")));
    assert_eq!(patch.hunks().len(), 1);
    let hunk = &patch.hunks()[0];
    assert_eq!(
        (
            hunk.old_start,
            hunk.old_lines,
            hunk.new_start,
            hunk.new_lines
        ),
        (1.0, 1.0, 1.0, 1.0)
    );
    assert_eq!(
        hunk.lines
            .iter()
            .map(|line| line.to_rust_string())
            .collect::<Vec<String>>(),
        ["-a", "+b"]
    );
}

#[test]
fn header_options_decide_which_headers_are_written() {
    let format = |header_options| {
        create_patch(
            Some(&s("f")),
            &s("a\n"),
            &s("b\n"),
            &Value::Undefined,
            &Value::Undefined,
            &mut options(&[("headerOptions", header_options)]),
        )
        .unwrap()
        .unwrap()
        .to_rust_string()
    };
    let mut include = jsdiff::js::value::JsObject::new();
    include.define(s("includeIndex"), Value::Bool(true));
    include.define(s("includeUnderline"), Value::Bool(true));
    include.define(s("includeFileHeaders"), Value::Bool(true));
    assert!(format(Value::Object(include)).starts_with("Index: f\n====="));
    assert_eq!(
        format(Value::Object(jsdiff::js::value::JsObject::new())),
        "@@ -1,1 +1,1 @@\n-a\n+b\n"
    );
}

#[test]
fn format_patch_writes_the_headers_of_the_constants() {
    let patch = structured_patch(
        Some(&s("f")),
        Some(&s("f")),
        &s("a\n"),
        &s("b\n"),
        &Value::Undefined,
        &Value::Undefined,
        &mut no_options(),
    )
    .unwrap()
    .unwrap();
    assert_eq!(
        format_patch(&patch, INCLUDE_HEADERS)
            .unwrap()
            .to_rust_string(),
        "Index: f\n\
         ===================================================================\n\
         --- f\n\
         +++ f\n\
         @@ -1,1 +1,1 @@\n\
         -a\n\
         +b\n"
    );
    assert_eq!(
        format_patch(&patch, FILE_HEADERS_ONLY)
            .unwrap()
            .to_rust_string(),
        "--- f\n+++ f\n@@ -1,1 +1,1 @@\n-a\n+b\n"
    );
    assert_eq!(
        format_patch(&patch, OMIT_HEADERS).unwrap().to_rust_string(),
        "@@ -1,1 +1,1 @@\n-a\n+b\n"
    );
}

#[test]
fn format_patches_joins_the_patches_of_a_multi_file_patch() {
    let patches = parse_patch(&s("Index: a\n--- a\n+++ a\n@@ -1 +1 @@\n-a\n+A\n\
         Index: b\n--- b\n+++ b\n@@ -1 +1 @@\n-b\n+B\n"))
    .unwrap();
    assert_eq!(patches.len(), 2);
    let formatted = format_patches(&patches, INCLUDE_HEADERS)
        .unwrap()
        .to_rust_string();
    assert_eq!(
        formatted,
        "Index: a\n\
         ===================================================================\n\
         --- a\n+++ a\n@@ -1,1 +1,1 @@\n-a\n+A\n\
         \n\
         Index: b\n\
         ===================================================================\n\
         --- b\n+++ b\n@@ -1,1 +1,1 @@\n-b\n+B\n"
    );
    let error = format_patches(&patches, OMIT_HEADERS).unwrap_err();
    assert!(error
        .message
        .to_rust_string()
        .starts_with("Cannot omit file headers"));
}

#[test]
fn format_patch_writes_git_headers_for_a_git_patch() {
    let mut patch = Patch::new();
    patch.set_flag(PatchKey::IsGit, true);
    patch.set_str(PatchKey::OldFileName, "a/f");
    patch.set_str(PatchKey::NewFileName, "b/f");
    patch.set_hunks(vec![Hunk::new(1.0, 1.0, 1.0, 1.0, vec![s("-a"), s("+b")])]);
    assert_eq!(
        format_patch(&patch, OMIT_HEADERS).unwrap().to_rust_string(),
        "diff --git a/f b/f\n--- a/f\n+++ b/f\n@@ -1,1 +1,1 @@\n-a\n+b\n"
    );

    let mut rename = Patch::new();
    rename.set_flag(PatchKey::IsGit, true);
    rename.set_flag(PatchKey::IsRename, true);
    rename.set_str(PatchKey::OldFileName, "a/old");
    rename.set_str(PatchKey::NewFileName, "b/new");
    rename.set_hunks(Vec::new());
    assert_eq!(
        format_patch(&rename, INCLUDE_HEADERS)
            .unwrap()
            .to_rust_string(),
        "diff --git a/old b/new\nrename from old\nrename to new\n"
    );

    let mut missing = Patch::new();
    missing.set_flag(PatchKey::IsGit, true);
    missing.set_hunks(Vec::new());
    assert_eq!(
        format_patch(&missing, INCLUDE_HEADERS).unwrap_err().message,
        "oldFileName must be specified for Git patches"
    );
}

#[test]
fn file_names_are_quoted_when_they_need_it() {
    let mut patch = Patch::new();
    patch.set_str(PatchKey::OldFileName, "f\u{e9}\t\"x\\");
    patch.set_str(PatchKey::NewFileName, "plain");
    patch.set_hunks(Vec::new());
    assert_eq!(
        format_patch(&patch, FILE_HEADERS_ONLY)
            .unwrap()
            .to_rust_string(),
        "--- \"f\\303\\251\\t\\\"x\\\\\"\n+++ plain\n"
    );
}

#[test]
fn a_hunk_of_zero_lines_has_its_start_lowered_by_one() {
    let mut patch = Patch::new();
    patch.set_hunks(vec![Hunk::new(1.0, 0.0, 1.0, 1.0, vec![s("+a")])]);
    assert_eq!(
        format_patch(&patch, OMIT_HEADERS).unwrap().to_rust_string(),
        "@@ -0,0 +1,1 @@\n+a\n"
    );
}
