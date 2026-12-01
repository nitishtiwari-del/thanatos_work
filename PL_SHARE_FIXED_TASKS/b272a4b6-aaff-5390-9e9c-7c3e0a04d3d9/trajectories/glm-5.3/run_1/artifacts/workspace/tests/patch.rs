// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! Tests for the patch functions, ported from the original's test/patch/*.

use jsdiff::patch::create::{
    create_patch, create_two_files_patch, format_patch, structured_patch, CreatePatchOptions,
    PatchOrPatches,
};
use jsdiff::patch::{Header, Patch};
use jsdiff::{
    apply_patch, parse_patch, reverse_patch, reverse_patches, ApplyPatchOptions, PatchInput,
};

/// The options of a patch function: no options, which gives the default context
/// of 4 and INCLUDE_HEADERS.
fn default_options() -> CreatePatchOptions<'static> {
    CreatePatchOptions {
        diff_options: jsdiff::diff::Options::new(None),
        context: None,
        header_options: None,
    }
}

fn s(text: &str) -> jsdiff::js::JsString {
    jsdiff::js::JsString::from(text)
}

fn header(text: Option<&str>) -> Header {
    match text {
        Some(text) => Header::Text(s(text)),
        None => Header::Absent,
    }
}

fn create_two_files(
    old_file_name: &str,
    new_file_name: &str,
    old_str: &str,
    new_str: &str,
    old_header: &str,
    new_header: &str,
) -> String {
    let (old_header, new_header) = (Some(old_header), Some(new_header));
    create_two_files_patch(
        Some(&s(old_file_name)),
        Some(&s(new_file_name)),
        &s(old_str),
        &s(new_str),
        header(old_header),
        header(new_header),
        &default_options(),
    )
    .unwrap()
    .unwrap()
    .to_rust_string()
}

fn create_one(
    file_name: &str,
    old_str: &str,
    new_str: &str,
    old_header: &str,
    new_header: &str,
) -> String {
    let (old_header, new_header) = (Some(old_header), Some(new_header));
    create_patch(
        Some(&s(file_name)),
        &s(old_str),
        &s(new_str),
        header(old_header),
        header(new_header),
        &default_options(),
    )
    .unwrap()
    .unwrap()
    .to_rust_string()
}

#[test]
fn create_patch_handles_files_with_the_last_line_changed() {
    assert_eq!(
        create_one(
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
         @@ -1,3 +1,4 @@\n\
         \x20line2\n\
         \x20line3\n\
         +line4\n\
         \x20line5\n"
    );
    assert_eq!(
        create_one(
            "test",
            "line2\nline3\nline4\n",
            "line2\nline3\nline4\nline5\n",
            "header1",
            "header2"
        ),
        "Index: test\n\
         ===================================================================\n\
         --- test\theader1\n\
         +++ test\theader2\n\
         @@ -1,3 +1,4 @@\n\
         \x20line2\n\
         \x20line3\n\
         \x20line4\n\
         +line5\n"
    );
    assert_eq!(
        create_one(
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
         @@ -1,4 +1,4 @@\n\
         \x20line1\n\
         \x20line2\n\
         \x20line3\n\
         -line4\n\
         +line44\n"
    );
    assert_eq!(
        create_one(
            "test",
            "line1\nline2\nline3\nline4\n",
            "line1\nline2\nline3\nline44\nline5\n",
            "header1",
            "header2"
        ),
        "Index: test\n\
         ===================================================================\n\
         --- test\theader1\n\
         +++ test\theader2\n\
         @@ -1,4 +1,5 @@\n\
         \x20line1\n\
         \x20line2\n\
         \x20line3\n\
         -line4\n\
         +line44\n\
         +line5\n"
    );
}

#[test]
fn create_two_files_patch_names_both_files() {
    let patch = create_two_files(
        "old.txt",
        "new.txt",
        "a\n",
        "b\n",
        "old header",
        "new header",
    );
    // With two different file names there is no Index line, just the file headers.
    assert_eq!(
        patch,
        "===================================================================\n--- old.txt\told header\n+++ new.txt\tnew header\n@@ -1,1 +1,1 @@\n-a\n+b\n"
    );
}

#[test]
fn create_patch_notes_a_missing_newline_on_the_new_side() {
    assert_eq!(
        create_one(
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
         @@ -1,4 +1,4 @@\n\
         \x20line1\n\
         \x20line2\n\
         \x20line3\n\
         -line4\n\
         +line4\n\
         \\ No newline at end of file\n"
    );
}

#[test]
fn create_patch_notes_a_missing_newline_on_the_old_side() {
    assert_eq!(
        create_one(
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
         @@ -1,4 +1,4 @@\n\
         \x20line1\n\
         \x20line2\n\
         \x20line3\n\
         -line4\n\
         \\ No newline at end of file\n\
         +line4\n"
    );
}

#[test]
fn create_patch_without_headers() {
    // createPatch always emits an `Index:` line when the file names match;
    // the hunk is what matters here.
    let patch = create_one("file", "foo\n", "foo\nbar\n", "", "");
    assert!(patch.contains("--- file\n+++ file\n@@ -1,1 +1,2 @@\n foo\n+bar\n"));
    assert!(patch.starts_with("Index: file\n===="));
}

#[test]
fn structured_patch_returns_hunks() {
    let patch = structured_patch(
        Some(&s("file1")),
        Some(&s("file2")),
        &s("line1\nline2\nline3\nline4\n"),
        &s("line1\nline2\nline5\nline4\n"),
        Header::Absent,
        Header::Absent,
        &default_options(),
    )
    .unwrap()
    .unwrap();
    assert_eq!(patch.hunks.len(), 1);
    let hunk = &patch.hunks[0];
    assert_eq!(hunk.old_start, 1.0);
    assert_eq!(hunk.old_lines, 4.0);
    assert_eq!(hunk.new_start, 1.0);
    assert_eq!(hunk.new_lines, 4.0);
    let lines: Vec<String> = hunk
        .lines
        .iter()
        .map(|line| line.to_rust_string())
        .collect();
    assert_eq!(
        lines,
        vec![" line1", " line2", "-line3", "+line5", " line4"]
    );
}

#[test]
fn format_patch_with_header_options() {
    let patch = parse_patch(&s("--- f\n+++ f\n@@ -1 +1 @@\n-a\n+b\n")).unwrap();
    let single = PatchOrPatches::Patch(&patch[0]);
    // INCLUDE_HEADERS is the default.
    let all = format_patch(&single, None).unwrap().to_rust_string();
    assert!(all.starts_with(
        "Index: f\n===================================================================\n"
    ));
    assert!(all.contains("--- f\n+++ f\n@@ -1,1 +1,1 @@\n-a\n+b\n"));

    let file_headers_only = format_patch(&single, Some(jsdiff::patch::create::FILE_HEADERS_ONLY))
        .unwrap()
        .to_rust_string();
    assert!(file_headers_only.starts_with("--- f\n"));
    assert!(!file_headers_only.contains("Index:"));

    let omit_headers = format_patch(&single, Some(jsdiff::patch::create::OMIT_HEADERS))
        .unwrap()
        .to_rust_string();
    assert_eq!(omit_headers, "@@ -1,1 +1,1 @@\n-a\n+b\n");
}

#[test]
fn format_patch_rejects_multi_file_patches_without_headers() {
    let patches = parse_patch(&s(
        "--- a\n+++ a\n@@ -1 +1 @@\n-a\n+b\n--- b\n+++ b\n@@ -1 +1 @@\n-a\n+b\n",
    ))
    .unwrap();
    let many = PatchOrPatches::Patches(&patches);
    let error = format_patch(&many, Some(jsdiff::patch::create::OMIT_HEADERS)).unwrap_err();
    assert_eq!(
        error.message.to_rust_string(),
        "Cannot omit file headers on a multi-file patch. (The result would be unparseable; \
         how would a tool trying to apply the patch know which changes are to which file?)"
    );
    // FILE_HEADERS_ONLY is fine for multiple files.
    assert!(format_patch(&many, Some(jsdiff::patch::create::FILE_HEADERS_ONLY)).is_ok());
}

#[test]
fn parse_patch_basic() {
    let patches = parse_patch(&s("@@ -1,3 +1,4 @@\n line2\n line3\n+line4\n line5")).unwrap();
    assert_eq!(patches.len(), 1);
    assert_eq!(patches[0].hunks.len(), 1);
    let hunk = &patches[0].hunks[0];
    assert_eq!(hunk.old_start, 1.0);
    assert_eq!(hunk.old_lines, 3.0);
    assert_eq!(hunk.new_start, 1.0);
    assert_eq!(hunk.new_lines, 4.0);
    let lines: Vec<String> = hunk.lines.iter().map(|l| l.to_rust_string()).collect();
    assert_eq!(lines, vec![" line2", " line3", "+line4", " line5"]);
}

#[test]
fn parse_patch_single_line_hunks() {
    let patches = parse_patch(&s("@@ -1 +1 @@\n-line3\n+line4")).unwrap();
    assert_eq!(patches.len(), 1);
    let hunk = &patches[0].hunks[0];
    assert_eq!(hunk.old_start, 1.0);
    assert_eq!(hunk.old_lines, 1.0);
    assert_eq!(hunk.new_start, 1.0);
    assert_eq!(hunk.new_lines, 1.0);
    let lines: Vec<String> = hunk.lines.iter().map(|l| l.to_rust_string()).collect();
    assert_eq!(lines, vec!["-line3", "+line4"]);
}

#[test]
fn parse_patch_multiple_hunks() {
    let patches = parse_patch(&s(
        "@@ -1,3 +1,4 @@\n line2\n line3\n+line4\n line5\n@@ -4,4 +1,3 @@\n line2\n line3\n-line4\n line5",
    ))
    .unwrap();
    assert_eq!(patches.len(), 1);
    assert_eq!(patches[0].hunks.len(), 2);
    let second = &patches[0].hunks[1];
    assert_eq!(second.old_start, 4.0);
    assert_eq!(second.old_lines, 4.0);
    assert_eq!(second.new_start, 1.0);
    assert_eq!(second.new_lines, 3.0);
    let lines: Vec<String> = second.lines.iter().map(|l| l.to_rust_string()).collect();
    assert_eq!(lines, vec![" line2", " line3", "-line4", " line5"]);
}

#[test]
fn parse_patch_file_names() {
    let patches = parse_patch(&s(
        "Index: file1.txt\n====\n--- file1.txt\n+++ file1.txt\n@@ -1 +1 @@\n-a\n+b\n",
    ))
    .unwrap();
    assert_eq!(patches.len(), 1);
    assert_eq!(
        patches[0].index.as_ref().map(|i| i.to_rust_string()),
        Some("file1.txt".to_string())
    );
    assert_eq!(
        patches[0]
            .old_file_name
            .as_ref()
            .map(|n| n.to_rust_string()),
        Some("file1.txt".to_string())
    );
    assert_eq!(
        patches[0]
            .new_file_name
            .as_ref()
            .map(|n| n.to_rust_string()),
        Some("file1.txt".to_string())
    );
}

#[test]
fn parse_patch_multiple_files() {
    let patches = parse_patch(&s(
        "Index: file1.txt\n====\n--- file1.txt\n+++ file1.txt\n@@ -1 +1 @@\n-a\n+b\n\
         Index: file2.txt\n====\n--- file2.txt\n+++ file2.txt\n@@ -1 +1 @@\n-c\n+d\n",
    ))
    .unwrap();
    assert_eq!(patches.len(), 2);
    assert_eq!(
        patches[1]
            .old_file_name
            .as_ref()
            .map(|n| n.to_rust_string()),
        Some("file2.txt".to_string())
    );
}

#[test]
fn parse_patch_notes_eofnl() {
    let patches = parse_patch(&s("@@ -1,1 +0,0 @@\n-line5\n\\ No newline at end of file")).unwrap();
    let hunk = &patches[0].hunks[0];
    assert_eq!(hunk.old_start, 1.0);
    assert_eq!(hunk.old_lines, 1.0);
    assert_eq!(hunk.new_start, 1.0);
    assert_eq!(hunk.new_lines, 0.0);
    let lines: Vec<String> = hunk.lines.iter().map(|l| l.to_rust_string()).collect();
    assert_eq!(lines, vec!["-line5", "\\ No newline at end of file"]);

    let patches = parse_patch(&s("@@ -0,0 +1 @@\n+line5\n\\ No newline at end of file")).unwrap();
    let hunk = &patches[0].hunks[0];
    assert_eq!(hunk.old_start, 1.0);
    assert_eq!(hunk.old_lines, 0.0);
    assert_eq!(hunk.new_start, 1.0);
    assert_eq!(hunk.new_lines, 1.0);
    let lines: Vec<String> = hunk.lines.iter().map(|l| l.to_rust_string()).collect();
    assert_eq!(lines, vec!["+line5", "\\ No newline at end of file"]);

    let patches = parse_patch(&s(
        "@@ -1 +1,2 @@\n+line4\n line5\n\\ No newline at end of file",
    ))
    .unwrap();
    let hunk = &patches[0].hunks[0];
    let lines: Vec<String> = hunk.lines.iter().map(|l| l.to_rust_string()).collect();
    assert_eq!(
        lines,
        vec!["+line4", " line5", "\\ No newline at end of file"]
    );
}

#[test]
fn parse_patch_throws_on_unpaired_file_headers() {
    let error = parse_patch(&s("Index: foo\n+++ bar\nblah")).unwrap_err();
    assert_eq!(
        error.message.to_rust_string(),
        "Missing \"--- ...\" file header for bar"
    );
    let error = parse_patch(&s("--- bar\n@@ -1 +1 @@\n-old\n+new")).unwrap_err();
    assert_eq!(
        error.message.to_rust_string(),
        "Missing \"+++ ...\" file header for bar"
    );
}

#[test]
fn parse_patch_git_headers() {
    let patches = parse_patch(&s(
        "diff --git a/file1.txt b/file1.txt\nindex 1234567..89abcde 100644\n--- a/file1.txt\n+++ b/file1.txt\n@@ -1 +1 @@\n-a\n+b\n",
    ))
    .unwrap();
    assert_eq!(patches.len(), 1);
    assert_eq!(patches[0].is_git, Some(true));
    assert_eq!(
        patches[0]
            .old_file_name
            .as_ref()
            .map(|n| n.to_rust_string()),
        Some("a/file1.txt".to_string())
    );
    assert_eq!(
        patches[0]
            .new_file_name
            .as_ref()
            .map(|n| n.to_rust_string()),
        Some("b/file1.txt".to_string())
    );

    let patches = parse_patch(&s(
        "diff --git a/old.txt b/new.txt\nsimilarity index 95%\nrename from old.txt\nrename to new.txt\n",
    ))
    .unwrap();
    assert_eq!(patches[0].is_rename, Some(true));
    assert_eq!(
        patches[0]
            .old_file_name
            .as_ref()
            .map(|n| n.to_rust_string()),
        Some("a/old.txt".to_string())
    );
    assert_eq!(
        patches[0]
            .new_file_name
            .as_ref()
            .map(|n| n.to_rust_string()),
        Some("b/new.txt".to_string())
    );

    let patches =
        parse_patch(&s("diff --git a/f b/f\nold mode 100644\nnew mode 100755\n")).unwrap();
    assert_eq!(
        patches[0].old_mode.as_ref().map(|m| m.to_rust_string()),
        Some("100644".to_string())
    );
    assert_eq!(
        patches[0].new_mode.as_ref().map(|m| m.to_rust_string()),
        Some("100755".to_string())
    );

    let patches = parse_patch(&s("diff --git a/f b/f\nnew file mode 100644\n")).unwrap();
    assert_eq!(patches[0].is_create, Some(true));
    let patches = parse_patch(&s("diff --git a/f b/f\ndeleted file mode 100644\n")).unwrap();
    assert_eq!(patches[0].is_delete, Some(true));
    let patches = parse_patch(&s("diff --git a/f b/f\nBinary files a/f and b/f differ\n")).unwrap();
    assert_eq!(patches[0].is_binary, Some(true));
}

#[test]
fn parse_patch_quoted_file_names() {
    let patches = parse_patch(&s("--- \"a\\tb\"\n+++ b\n")).unwrap();
    assert_eq!(
        patches[0]
            .old_file_name
            .as_ref()
            .map(|n| n.to_rust_string()),
        Some("a\tb".to_string())
    );
    // Octal escapes are decoded as UTF-8.
    let patches = parse_patch(&s("--- \"a\\303\\251b\"\n+++ b\n")).unwrap();
    assert_eq!(
        patches[0]
            .old_file_name
            .as_ref()
            .map(|n| n.to_rust_string()),
        Some("aéb".to_string())
    );
    // A leading byte order mark is dropped, as TextDecoder drops it.
    let patches = parse_patch(&s("--- \"\\357\\273\\277a\"\n+++ b\n")).unwrap();
    assert_eq!(
        patches[0]
            .old_file_name
            .as_ref()
            .map(|n| n.to_rust_string()),
        Some("a".to_string())
    );
}

#[test]
fn apply_patch_changes_the_last_line() {
    let options = ApplyPatchOptions {
        options: jsdiff::diff::Options::new(None),
    };
    let result = apply_patch(
        &s("line2\nline3\nline5\n"),
        &PatchInput::Text(&s(
            "Index: test\n====\n--- test\theader1\n+++ test\theader2\n@@ -1,3 +1,4 @@\n line2\n line3\n+line4\n line5\n",
        )),
        &options,
    )
    .unwrap()
    .unwrap();
    assert_eq!(result.to_rust_string(), "line2\nline3\nline4\nline5\n");

    let result = apply_patch(
        &s("line2\nline3\nline4\n"),
        &PatchInput::Text(&s(
            "Index: test\n====\n--- test\theader1\n+++ test\theader2\n@@ -1,3 +1,4 @@\n line2\n line3\n line4\n+line5\n",
        )),
        &options,
    )
    .unwrap()
    .unwrap();
    assert_eq!(result.to_rust_string(), "line2\nline3\nline4\nline5\n");
}

#[test]
fn apply_patch_fails_on_mismatch() {
    let options = ApplyPatchOptions {
        options: jsdiff::diff::Options::new(None),
    };
    let result = apply_patch(
        &s("line2\nline2\nline5\n"),
        &PatchInput::Text(&s(
            "--- test\theader1\n+++ test\theader2\n@@ -1,3 +1,4 @@\n line2\n line3\n+line4\n line5\n",
        )),
        &options,
    )
    .unwrap();
    assert!(result.is_none());
}

#[test]
fn apply_patch_accepts_structured_patches() {
    let options = ApplyPatchOptions {
        options: jsdiff::diff::Options::new(None),
    };
    let patches = parse_patch(&s("--- f\n+++ f\n@@ -1 +1 @@\n-a\n+b\n")).unwrap();
    let result = apply_patch(&s("a\n"), &PatchInput::Patch(&patches[0]), &options)
        .unwrap()
        .unwrap();
    assert_eq!(result.to_rust_string(), "b\n");
}

#[test]
fn apply_patch_errors_on_multiple_indexes() {
    let options = ApplyPatchOptions {
        options: jsdiff::diff::Options::new(None),
    };
    let patches = parse_patch(&s(
        "--- a\n+++ a\n@@ -1 +1 @@\n-a\n+b\n--- b\n+++ b\n@@ -1 +1 @@\n-a\n+b\n",
    ))
    .unwrap();
    let error = apply_patch(&s("a\n"), &PatchInput::Patches(&patches), &options).unwrap_err();
    assert_eq!(
        error.message.to_rust_string(),
        "applyPatch only works with a single input."
    );
}

#[test]
fn apply_patch_with_fuzz_factor() {
    // The options of applyPatch with the given fuzz factor.
    let fuzz = |factor: f64| jsdiff::js::JsValue::Number(factor);

    // A fuzz factor allows mismatches caused by the presence of extra lines in
    // the file, as the original's own test of this option shows.
    let source =
        "line1\nline2\nline2.5\nline3\nline4\nline6\nline7\nline8\nline8.5\nline9\nline10\n";
    let patch = concat!(
        "--- foo.txt\t2024-07-19 09:58:02.489059795 +0100\n",
        "+++ bar.txt\t2024-07-19 09:58:24.768153252 +0100\n",
        "@@ -2,8 +2,8 @@\n",
        " line2\n",
        " line3\n",
        " line4\n",
        "+line5\n",
        " line6\n",
        " line7\n",
        " line8\n",
        "-line9\n",
        " line10\n",
    );
    let mut obj = jsdiff::js::JsObject::new();
    obj.define("fuzzFactor", fuzz(2.0));
    let options = ApplyPatchOptions {
        options: jsdiff::diff::Options::new(Some(&obj)),
    };
    let result = apply_patch(&s(source), &PatchInput::Text(&s(patch)), &options)
        .unwrap()
        .unwrap();
    assert_eq!(
        result.to_rust_string(),
        "line1\nline2\nline2.5\nline3\nline4\nline5\nline6\nline7\nline8\nline8.5\nline10\n"
    );
    // With no fuzz factor, the extra lines are too many.
    let options = ApplyPatchOptions {
        options: jsdiff::diff::Options::new(None),
    };
    assert!(
        apply_patch(&s(source), &PatchInput::Text(&s(patch)), &options)
            .unwrap()
            .is_none()
    );
    // And a mismatch in a line the hunk deletes is never tolerated.
    let source_without =
        "line1\nline2\nline2.5\nline3\nline4\nline6\nline7\nline8\nline8.5\nlineX\nline10\n";
    let mut obj = jsdiff::js::JsObject::new();
    obj.define("fuzzFactor", fuzz(2.0));
    let options = ApplyPatchOptions {
        options: jsdiff::diff::Options::new(Some(&obj)),
    };
    assert!(
        apply_patch(&s(source_without), &PatchInput::Text(&s(patch)), &options)
            .unwrap()
            .is_none()
    );
}

#[test]
fn apply_patch_at_an_offset() {
    // The hunk says it applies at line 1 but the context only matches later.
    let options = ApplyPatchOptions {
        options: jsdiff::diff::Options::new(None),
    };
    let result = apply_patch(
        &s("junk\njunk\nalpha\nbeta\n"),
        &PatchInput::Text(&s("--- f\n+++ f\n@@ -1,2 +1,2 @@\n alpha\n-beta\n+gamma\n")),
        &options,
    )
    .unwrap()
    .unwrap();
    assert_eq!(result.to_rust_string(), "junk\njunk\nalpha\ngamma\n");
}

#[test]
fn apply_patch_with_line_ending_conversion() {
    let options = ApplyPatchOptions {
        options: jsdiff::diff::Options::new(None),
    };
    // A Unix patch applied to a Windows file: the patch is converted.
    let result = apply_patch(
        &s("a\r\nb\r\nc\r\n"),
        &PatchInput::Text(&s("--- f\n+++ f\n@@ -1,2 +1,2 @@\n a\n-b\n+c\n")),
        &options,
    )
    .unwrap()
    .unwrap();
    assert_eq!(result.to_rust_string(), "a\r\nc\r\nc\r\n");

    // A Windows patch applied to a Unix file.
    let result = apply_patch(
        &s("a\nb\nc\n"),
        &PatchInput::Text(&s(
            "--- f\r\n+++ f\r\n@@ -1,2 +1,2 @@\r\n a\r\n-b\r\n+c\r\n",
        )),
        &options,
    )
    .unwrap()
    .unwrap();
    assert_eq!(result.to_rust_string(), "a\nc\nc\n");
}

#[test]
fn reverse_patch_is_the_inverse() {
    let file1 = "line1\nline2\nline3\nline4\n";
    let file2 = "line1\nline2\nline5\nline4\n";
    let patch = structured_patch(
        Some(&s("file1")),
        Some(&s("file2")),
        &s(file1),
        &s(file2),
        Header::Absent,
        Header::Absent,
        &default_options(),
    )
    .unwrap()
    .unwrap();
    let reversed = reverse_patch(&patch);
    let formatted = format_patch(&PatchOrPatches::Patch(&reversed), None)
        .unwrap()
        .to_rust_string();
    assert_eq!(
        formatted,
        "===================================================================\n\
         --- file2\n\
         +++ file1\n\
         @@ -1,4 +1,4 @@\n\
         \x20line1\n\
         \x20line2\n\
         +line3\n\
         -line5\n\
         \x20line4\n"
    );
    let options = ApplyPatchOptions {
        options: jsdiff::diff::Options::new(None),
    };
    let result = apply_patch(&s(file2), &PatchInput::Patch(&reversed), &options)
        .unwrap()
        .unwrap();
    assert_eq!(result.to_rust_string(), file1);
}

#[test]
fn reverse_patch_of_an_array_reverses_the_order() {
    let patches = parse_patch(&s(
        "Index: file1.txt\n====\n--- file1.txt\n+++ file1.txt\n@@ -1 +1 @@\n-a\n+b\n\
         Index: file2.txt\n====\n--- file2.txt\n+++ file2.txt\n@@ -1 +1 @@\n-c\n+d\n",
    ))
    .unwrap();
    let reversed = reverse_patches(&patches);
    let formatted = format_patch(&PatchOrPatches::Patches(&reversed), None)
        .unwrap()
        .to_rust_string();
    assert!(formatted.starts_with("Index: file2.txt\n"));
    assert!(formatted.contains("Index: file1.txt\n"));
}

#[test]
fn reverse_patch_swaps_creation_and_deletion() {
    let mut patch = Patch::new();
    patch.is_git = Some(true);
    patch.old_file_name = Some(s("/dev/null"));
    patch.new_file_name = Some(s("b/f"));
    patch.is_create = Some(true);
    patch.new_mode = Some(s("100755"));
    patch.hunks = vec![jsdiff::patch::Hunk::new(0.0, 0.0, 1.0, 1.0, vec![s("+a")])];
    let reversed = reverse_patch(&patch);
    // `isCreate: structuredPatch.isDelete`: the source has no isDelete, so the
    // reversed patch has none either; its isDelete takes the source's isCreate.
    assert_eq!(reversed.is_create, None);
    assert_eq!(reversed.is_delete, Some(true));
    assert_eq!(
        reversed.old_file_name.as_ref().map(|n| n.to_rust_string()),
        Some("a/f".to_string())
    );
    assert_eq!(
        reversed.new_file_name.as_ref().map(|n| n.to_rust_string()),
        Some("/dev/null".to_string())
    );
    assert_eq!(
        reversed.old_mode.as_ref().map(|m| m.to_rust_string()),
        Some("100755".to_string())
    );
}

#[test]
fn apply_patches_applies_each_file() {
    use jsdiff::apply_patches;
    let options = ApplyPatchOptions {
        options: jsdiff::diff::Options::new(None),
    };
    let patch = PatchInput::Text(&s(
        "--- a\n+++ a\n@@ -1 +1 @@\n-a\n+b\n--- c\n+++ c\n@@ -1 +1 @@\n-c\n+d\n",
    ));
    let files = [("a", "a\n"), ("c", "c\n")];
    let outcome = apply_patches(&patch, &options, &mut |index: &Patch| {
        let name = index
            .old_file_name
            .as_ref()
            .map(|n| n.to_rust_string())
            .unwrap_or_default();
        files
            .iter()
            .find(|(file, _)| *file == name)
            .map(|(_, content)| s(content))
            .ok_or_else(|| jsdiff::js::JsError::error(format!("no such file: {name}")))
    })
    .expect("applyPatches should succeed");
    assert_eq!(outcome.results.len(), 2);
    assert_eq!(
        outcome.results[0]
            .content
            .as_ref()
            .map(|c| c.to_rust_string()),
        Some("b\n".to_string())
    );
    assert_eq!(
        outcome.results[1]
            .content
            .as_ref()
            .map(|c| c.to_rust_string()),
        Some("d\n".to_string())
    );
    assert!(outcome.error.is_none());
}
