// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Applying patches.

mod support;

use jsdiff::js::error::JsError;
use jsdiff::js::string::JsStr;
use jsdiff::js::value::Value;
use jsdiff::options::Options;
use jsdiff::patch::apply::{apply_patch, apply_patches, PatchResult, PatchesHandler};
use jsdiff::patch::parse::parse_patch;
use jsdiff::patch::{Patch, PatchKey};
use support::{no_options, options, s};

fn apply(source: &str, patch: &str, options: &Options) -> Option<String> {
    let patches = parse_patch(&s(patch)).unwrap();
    apply_patch(&s(source), &patches, options)
        .unwrap()
        .map(|text| text.to_rust_string())
}

fn fuzz(factor: f64) -> Options {
    options(&[("fuzzFactor", Value::Number(factor))])
}

#[test]
fn applies_a_patch_that_changes_the_last_line() {
    assert_eq!(
        apply(
            "line2\nline3\nline5\n",
            "Index: test\n\
             ===================================================================\n\
             --- test\theader1\n\
             +++ test\theader2\n\
             @@ -1,3 +1,4 @@\n line2\n line3\n+line4\n line5\n",
            &no_options()
        ),
        Some("line2\nline3\nline4\nline5\n".to_string())
    );
}

#[test]
fn applies_a_patch_without_an_index_header() {
    assert_eq!(
        apply(
            "line2\nline3\nline5\n",
            "--- test\theader1\n+++ test\theader2\n@@ -1,3 +1,4 @@\n line2\n line3\n+line4\n line5\n",
            &no_options()
        ),
        Some("line2\nline3\nline4\nline5\n".to_string())
    );
}

#[test]
fn fails_on_mismatch() {
    assert_eq!(
        apply(
            "line2\nline2\nline5\n",
            "--- test\n+++ test\n@@ -1,3 +1,4 @@\n line2\n line3\n+line4\n line5\n",
            &no_options()
        ),
        None
    );
}

#[test]
fn errors_if_passed_more_than_one_patch() {
    let patches = parse_patch(&s(
        "--- a\n+++ a\n@@ -1 +1 @@\n-a\n+A\n--- b\n+++ b\n@@ -1 +1 @@\n-b\n+B\n",
    ))
    .unwrap();
    let error = apply_patch(&s(""), &patches, &no_options()).unwrap_err();
    assert_eq!(error.message, "applyPatch only works with a single input.");
}

#[test]
fn applies_a_hunk_at_an_offset_from_where_it_says_it_goes() {
    let patch = "--- f\n+++ f\n@@ -5,3 +5,3 @@\n b\n-c\n+C\n d\n";
    // The hunk fits two lines earlier than its header says.
    assert_eq!(
        apply("a\nb\nc\nd\ne\n", patch, &no_options()),
        Some("a\nb\nC\nd\ne\n".to_string())
    );
    // And later than its header says.
    assert_eq!(
        apply("x\ny\nz\na\nb\nc\nd\ne\n", patch, &no_options()),
        Some("x\ny\nz\na\nb\nC\nd\ne\n".to_string())
    );
}

#[test]
fn fails_if_a_line_to_delete_does_not_match_even_with_fuzz() {
    let patch = "--- foo.txt\n+++ foo.txt\n@@ -1,4 +1,3 @@\n foo\n-bar\n baz\n qux\n";
    assert_eq!(
        apply("foo\nbar\nbaz\nqux\n", patch, &fuzz(99.0)),
        Some("foo\nbaz\nqux\n".to_string())
    );
    assert_eq!(
        apply("foo\nSOMETHING ELSE\nbaz\nqux\n", patch, &fuzz(99.0)),
        None
    );
}

#[test]
fn fails_if_a_line_next_to_an_insertion_does_not_match_whatever_the_fuzz() {
    let patch =
        "--- test\n+++ test\n@@ -1,5 +1,6 @@\n lineA\n lineB\n lineC\n+lineNEW\n lineX\n lineE\n";
    assert_eq!(
        apply("lineA\nlineB\nlineC\nlineD\nlineE\n", patch, &fuzz(10.0)),
        None
    );
}

#[test]
fn a_fuzz_factor_allows_extra_lines() {
    let source =
        "line1\nline2\nline2.5\nline3\nline4\nline6\nline7\nline8\nline8.5\nline9\nline10\n";
    let patch = "--- foo.txt\n+++ bar.txt\n@@ -2,8 +2,8 @@\n line2\n line3\n line4\n+line5\n \
                 line6\n line7\n line8\n-line9\n line10\n";
    assert_eq!(
        apply(source, patch, &fuzz(2.0)),
        Some(
            "line1\nline2\nline2.5\nline3\nline4\nline5\nline6\nline7\nline8\nline8.5\nline10\n"
                .to_string()
        )
    );
}

#[test]
fn a_fuzz_factor_allows_missing_lines() {
    let source = "line1\nline2\nline4\nline6\nline7\nline9\nline10\n";
    let patch = "--- foo.txt\n+++ bar.txt\n@@ -2,8 +2,8 @@\n line2\n line3\n line4\n+line5\n \
                 line6\n line7\n line8\n-line9\n line10\n";
    assert_eq!(
        apply(source, patch, &fuzz(2.0)),
        Some("line1\nline2\nline4\nline5\nline6\nline7\nline10\n".to_string())
    );
}

#[test]
fn a_fuzz_factor_allows_changed_lines() {
    let source = "line1\nline2\nlineTHREE\nline4\nline6\nline7\nlineEIGHT\nline9\nline10\n";
    let patch = "--- foo.txt\n+++ bar.txt\n@@ -2,8 +2,8 @@\n line2\n line3\n line4\n+line5\n \
                 line6\n line7\n line8\n-line9\n line10\n";
    assert_eq!(
        apply(source, patch, &fuzz(2.0)),
        Some(
            "line1\nline2\nlineTHREE\nline4\nline5\nline6\nline7\nlineEIGHT\nline10\n".to_string()
        )
    );
}

#[test]
fn fails_if_more_context_mismatches_than_the_fuzz_factor_allows() {
    let source =
        "line1\nline2\nline2.5\nline3\nline4\nline6\nline6.5\nline7\nline8\nline8.5\nline9\nline10\n";
    let patch = "--- foo.txt\n+++ bar.txt\n@@ -2,8 +2,8 @@\n line2\n line3\n line4\n+line5\n \
                 line6\n line7\n line8\n-line9\n line10\n";
    assert_eq!(apply(source, patch, &fuzz(2.0)), None);
    assert!(apply(source, patch, &fuzz(3.0)).is_some());
}

#[test]
fn rejects_negative_or_fractional_fuzz_factors() {
    let patch = "--- f\n+++ f\n@@ -1 +1 @@\n-a\n+b\n";
    for value in [
        Value::Number(-1.0),
        Value::Number(1.5),
        Value::string("1"),
        Value::Bool(true),
    ] {
        let patches = parse_patch(&s(patch)).unwrap();
        let error =
            apply_patch(&s("a\n"), &patches, &options(&[("fuzzFactor", value)])).unwrap_err();
        assert_eq!(error.message, "fuzzFactor must be a non-negative integer");
    }
}

#[test]
fn converts_a_unix_patch_for_a_windows_file_and_the_other_way_round() {
    let unix_patch = "--- f\n+++ f\n@@ -1,3 +1,3 @@\n line1\n-line2\n+LINE2\n line3\n";
    assert_eq!(
        apply("line1\r\nline2\r\nline3\r\n", unix_patch, &no_options()),
        Some("line1\r\nLINE2\r\nline3\r\n".to_string())
    );
    let win_patch = "--- f\n+++ f\n@@ -1,3 +1,3 @@\r\n line1\r\n-line2\r\n+LINE2\r\n line3\r\n";
    assert_eq!(
        apply("line1\nline2\nline3\n", win_patch, &no_options()),
        Some("line1\nLINE2\nline3\n".to_string())
    );
    // Not with the conversion turned off.
    assert_eq!(
        apply(
            "line1\r\nline2\r\nline3\r\n",
            unix_patch,
            &options(&[("autoConvertLineEndings", Value::Bool(false))])
        ),
        None
    );
}

#[test]
fn leaves_the_line_endings_alone_for_a_file_with_mixed_endings() {
    let patch = "--- f\n+++ f\n@@ -1,3 +1,3 @@\n line1\n-line2\n+LINE2\n line3\n";
    assert_eq!(
        apply("line1\r\nline2\nline3\r\n", patch, &no_options()),
        None
    );
}

#[test]
fn handles_the_newline_at_the_end_of_the_file() {
    // Adding a newline that is already there fails without fuzz and is ignored with it.
    let add = "--- f\n+++ f\n@@ -1 +1 @@\n-a\n\\ No newline at end of file\n+a\n";
    assert_eq!(apply("a\n", add, &no_options()), None);
    assert_eq!(apply("a\n", add, &fuzz(1.0)), Some("a\n".to_string()));
    assert_eq!(apply("a", add, &no_options()), Some("a\n".to_string()));

    // And removing one that is not there.
    let remove = "--- f\n+++ f\n@@ -1 +1 @@\n-a\n+a\n\\ No newline at end of file\n";
    assert_eq!(apply("a", remove, &no_options()), None);
    assert_eq!(apply("a\n", remove, &no_options()), Some("a".to_string()));
}

#[test]
fn applies_a_patch_that_creates_or_truncates_a_file() {
    assert_eq!(
        apply("", "--- f\n+++ f\n@@ -0,0 +1,2 @@\n+a\n+b\n", &no_options()),
        Some("a\nb\n".to_string())
    );
    assert_eq!(
        apply(
            "a\nb\n",
            "--- f\n+++ f\n@@ -1,2 +0,0 @@\n-a\n-b\n",
            &no_options()
        ),
        Some("".to_string())
    );
}

#[test]
fn an_empty_patch_leaves_the_source_alone() {
    assert_eq!(
        apply("a\nb\n", "", &no_options()),
        Some("a\nb\n".to_string())
    );
}

/// Collects what `applyPatches` reports, like the command's callbacks do.
struct Files {
    files: Vec<(String, String)>,
    results: Vec<(Option<String>, Option<String>)>,
    error: Option<JsError>,
}

impl PatchesHandler for Files {
    fn load_file(&mut self, index: &Patch) -> Result<JsStr, JsError> {
        let name = index
            .str(PatchKey::OldFileName)
            .map(|name| name.to_rust_string());
        match name.and_then(|name| {
            self.files
                .iter()
                .find(|(file, _)| *file == name)
                .map(|(_, content)| content.clone())
        }) {
            Some(content) => Ok(s(&content)),
            None => Err(JsError::error("no such file")),
        }
    }

    fn patched(&mut self, index: &Patch, content: &PatchResult) -> Result<(), JsError> {
        self.results.push((
            index
                .str(PatchKey::NewFileName)
                .map(|name| name.to_rust_string()),
            content.as_ref().map(|text| text.to_rust_string()),
        ));
        Ok(())
    }

    fn complete(&mut self, error: Option<JsError>) {
        self.error = error;
    }
}

#[test]
fn apply_patches_patches_every_file_of_a_multi_file_patch() {
    let patches = parse_patch(&s(
        "--- a\n+++ a\n@@ -1 +1 @@\n-a\n+A\n--- b\n+++ b\n@@ -1 +1 @@\n-b\n+B\n",
    ))
    .unwrap();
    let mut handler = Files {
        files: vec![
            ("a".to_string(), "a\n".to_string()),
            ("b".to_string(), "b\n".to_string()),
        ],
        results: Vec::new(),
        error: None,
    };
    apply_patches(&patches, &mut handler, &no_options()).unwrap();
    assert!(handler.error.is_none());
    assert_eq!(
        handler.results,
        [
            (Some("a".to_string()), Some("A\n".to_string())),
            (Some("b".to_string()), Some("B\n".to_string())),
        ]
    );
}

#[test]
fn apply_patches_stops_at_the_first_file_it_cannot_load() {
    let patches = parse_patch(&s(
        "--- a\n+++ a\n@@ -1 +1 @@\n-a\n+A\n--- b\n+++ b\n@@ -1 +1 @@\n-b\n+B\n",
    ))
    .unwrap();
    let mut handler = Files {
        files: vec![("b".to_string(), "b\n".to_string())],
        results: Vec::new(),
        error: None,
    };
    apply_patches(&patches, &mut handler, &no_options()).unwrap();
    assert_eq!(
        handler.error.map(|error| error.message.to_rust_string()),
        Some("no such file".to_string())
    );
    assert!(handler.results.is_empty());
}

#[test]
fn apply_patches_reports_a_patch_that_does_not_fit() {
    let patches = parse_patch(&s("--- a\n+++ a\n@@ -1 +1 @@\n-nope\n+A\n")).unwrap();
    let mut handler = Files {
        files: vec![("a".to_string(), "a\n".to_string())],
        results: Vec::new(),
        error: None,
    };
    apply_patches(&patches, &mut handler, &no_options()).unwrap();
    assert_eq!(handler.results, [(Some("a".to_string()), None)]);
}
