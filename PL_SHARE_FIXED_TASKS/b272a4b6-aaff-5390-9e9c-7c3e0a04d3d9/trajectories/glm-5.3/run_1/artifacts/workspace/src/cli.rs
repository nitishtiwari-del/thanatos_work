// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! The `jsdiff` command: it reads one JSON request per line on standard input and
//! writes one JSON response per line on standard output.
//!
//! A request is a JSON object with an `op` member naming the operation and the members
//! that operation reads; any other member is ignored. A request that fails gets an
//! error response with the `name` and `message` of the error that was thrown.

use crate::convert::{convert_changes_to_xml, dmp_value};
use crate::diff::array::diff_arrays;
use crate::diff::character::diff_chars;
use crate::diff::css::diff_css;
use crate::diff::json::{canonicalize, diff_json};
use crate::diff::line::{diff_lines, diff_trimmed_lines};
use crate::diff::sentence::diff_sentences;
use crate::diff::word::{diff_words, diff_words_with_space};
use crate::diff::{Change, Options};
use crate::js::{json_parse, json_stringify, JsError, JsObject, JsString, JsValue};
use crate::patch::apply::{apply_patch, apply_patches, ApplyPatchOptions, PatchInput};
use crate::patch::create::{
    create_patch, create_two_files_patch, format_patch, structured_patch, CreatePatchOptions,
    HeaderOptions, PatchOrPatches, FILE_HEADERS_ONLY, INCLUDE_HEADERS, OMIT_HEADERS,
};
use crate::patch::parse::parse_patch;
use crate::patch::reverse::{reverse_patch, reverse_patches};
use crate::patch::{Header, Patch};
use std::io::{Read, Write};

const USAGE: &str = "usage: jsdiff < requests.jsonl\n\
                     \n\
                     Reads one JSON request per line on standard input and writes one JSON response per line.\n\
                     Request: {\"op\":NAME,...}; operations: diffChars, diffWords, diffWordsWithSpace, diffLines, diffTrimmedLines,\n\
                     diffSentences, diffCss, diffJson, diffArrays, canonicalize, structuredPatch, createTwoFilesPatch, createPatch,\n\
                     formatPatch, parsePatch, applyPatch, applyPatches, reversePatch.\n";

/// The options the command drops, because a JSON request cannot carry them.
const DROPPED_OPTIONS: &[&str] = &[
    "callback",
    "timeout",
    "intlSegmenter",
    "comparator",
    "compareLine",
    "stringifyReplacer",
    "loadFile",
    "patched",
    "complete",
];

const PATCH_STRINGS: &[&str] = &[
    "oldFileName",
    "newFileName",
    "oldHeader",
    "newHeader",
    "index",
    "oldMode",
    "newMode",
];
const PATCH_BOOLEANS: &[&str] = &[
    "isGit", "isRename", "isCopy", "isCreate", "isDelete", "isBinary",
];
const HUNK_NUMBERS: &[&str] = &["oldStart", "oldLines", "newStart", "newLines"];

/// The text of `JSON.stringify(value)` inside a message, where `undefined` (which
/// `JSON.stringify` does not serialise) reads as the string "undefined".
fn stringify_for_message(value: &JsValue) -> String {
    json_stringify(value)
        .map(|text| text.to_rust_string())
        .unwrap_or_else(|| "undefined".to_string())
}

/// `RequestError`: the command's own error class.
fn request_error(message: impl Into<JsString>) -> JsError {
    JsError::new("RequestError", message)
}

/// Whether a value is a JSON object (not an array, not null).
fn is_object(value: &JsValue) -> bool {
    matches!(value, JsValue::Object(_))
}

/// `options(request)`: the request's `options` member, without the members the command
/// drops. `None` is an absent member.
fn options(request: &JsObject) -> Result<Option<JsObject>, JsError> {
    let value = match request.get("options") {
        None | Some(JsValue::Undefined) => return Ok(None),
        Some(value) => value,
    };
    if !is_object(value) {
        return Err(request_error("options must be an object"));
    }
    let source = value.as_object().expect("checked to be an object");
    let mut copy = JsObject::new();
    for (key, member) in source.entries() {
        if DROPPED_OPTIONS.iter().any(|dropped| key == dropped) {
            continue;
        }
        copy.define_key(key.clone(), member.clone());
    }
    Ok(Some(copy))
}

/// `patchOptions(r)`: the options of the patch creation operations, whose
/// `headerOptions` member the command converts before the library sees it.
fn patch_options(request: &JsObject) -> Result<Option<JsObject>, JsError> {
    let mut copy = match options(request)? {
        Some(copy) => copy,
        None => return Ok(None),
    };
    if let Some(value) = copy.get("headerOptions") {
        match header_options_value(value)? {
            Some(converted) => copy.define("headerOptions", header_options_member(converted)),
            None => copy.delete("headerOptions"),
        }
    }
    Ok(Some(copy))
}

/// The value the library receives for a `headerOptions` member that is one of the
/// constants: the command passes the constant object itself, whose members are read
/// with truthiness.
fn header_options_member(options: HeaderOptions) -> JsValue {
    let mut object = JsObject::new();
    object.define("includeIndex", JsValue::Bool(options.include_index));
    object.define("includeUnderline", JsValue::Bool(options.include_underline));
    object.define(
        "includeFileHeaders",
        JsValue::Bool(options.include_file_headers),
    );
    JsValue::object(object)
}

/// `headerOptions(value)`: absent, null (passed as undefined), an object, or one of the
/// constant names.
fn header_options(value: Option<&JsValue>) -> Result<Option<HeaderOptions>, JsError> {
    let value = match value {
        None | Some(JsValue::Undefined) | Some(JsValue::Null) => return Ok(None),
        Some(value) => value,
    };
    let options = match value {
        JsValue::Object(object) => {
            let object = object.as_ref();
            let include = |name: &str| object.get(name).is_some_and(|member| member.is_truthy());
            HeaderOptions {
                include_index: include("includeIndex"),
                include_underline: include("includeUnderline"),
                include_file_headers: include("includeFileHeaders"),
            }
        }
        JsValue::Str(s) if s == "INCLUDE_HEADERS" => INCLUDE_HEADERS,
        JsValue::Str(s) if s == "FILE_HEADERS_ONLY" => FILE_HEADERS_ONLY,
        JsValue::Str(s) if s == "OMIT_HEADERS" => OMIT_HEADERS,
        _ => {
            return Err(request_error(
                "headerOptions must be an object or a constant name",
            ))
        }
    };
    Ok(Some(options))
}

fn header_options_value(value: &JsValue) -> Result<Option<HeaderOptions>, JsError> {
    header_options(Some(value))
}

/// `string(request, member)`: a member that must be a string.
fn string<'a>(request: &'a JsObject, member: &str) -> Result<&'a JsString, JsError> {
    match request.get(member) {
        Some(JsValue::Str(s)) => Ok(s),
        _ => Err(request_error(format!("{member} must be a string"))),
    }
}

/// `optionalString(request, member)`: a member that must be a string or absent.
fn optional_string<'a>(
    request: &'a JsObject,
    member: &str,
) -> Result<Option<&'a JsString>, JsError> {
    match request.get(member) {
        None | Some(JsValue::Undefined) => Ok(None),
        Some(JsValue::Str(s)) => Ok(Some(s)),
        _ => Err(request_error(format!("{member} must be a string"))),
    }
}

/// `header(request, member)`: a member that must be a string, null or absent.
/// `header(request, member)`: absent, null or a string, as `headerOptions` reads it.
fn header(request: &JsObject, member: &str) -> Result<Header, JsError> {
    match request.get(member) {
        None | Some(JsValue::Undefined) => Ok(Header::Absent),
        Some(JsValue::Null) => Ok(Header::Null),
        Some(JsValue::Str(s)) => Ok(Header::Text(s.clone())),
        _ => Err(request_error(format!("{member} must be a string or null"))),
    }
}

/// `array(request, member)`: a member that must be an array.
fn array<'a>(request: &'a JsObject, member: &str) -> Result<&'a [JsValue], JsError> {
    match request.get(member) {
        Some(JsValue::Array(items)) => Ok(items),
        _ => Err(request_error(format!("{member} must be an array"))),
    }
}

/// `checkPatch(patch)`: checks one structured patch as the command receives it, and
/// builds it. The reasons are the `RequestError` messages after "invalid patch: ".
fn check_patch(value: &JsValue) -> Result<Patch, JsError> {
    if !is_object(value) {
        return Err(request_error("invalid patch: a patch must be an object"));
    }
    let object = value.as_object().expect("checked to be an object");
    // `Array.isArray(patch.hunks)` is checked before the members are.
    if !matches!(object.get("hunks"), Some(JsValue::Array(_))) {
        return Err(request_error("invalid patch: hunks must be an array"));
    }
    for (name, member) in object.entries() {
        if name == "hunks" {
            continue;
        }
        if PATCH_STRINGS.iter().any(|allowed| name == allowed) {
            if !matches!(member, JsValue::Str(_)) {
                return Err(request_error(format!(
                    "invalid patch: {} must be a string",
                    name.to_rust_string()
                )));
            }
        } else if PATCH_BOOLEANS.iter().any(|allowed| name == allowed) {
            if !matches!(member, JsValue::Bool(_)) {
                return Err(request_error(format!(
                    "invalid patch: {} must be a boolean",
                    name.to_rust_string()
                )));
            }
        } else {
            return Err(request_error(format!(
                "invalid patch: unknown member {}",
                quoted(name)
            )));
        }
    }
    let hunks = match object.get("hunks") {
        Some(JsValue::Array(hunks)) => hunks,
        _ => return Err(request_error("invalid patch: hunks must be an array")),
    };
    for (i, hunk_value) in hunks.iter().enumerate() {
        if !is_object(hunk_value) {
            return Err(request_error(format!(
                "invalid patch: hunk {i} must be an object"
            )));
        }
        let hunk_object = hunk_value.as_object().expect("checked to be an object");
        for name in hunk_object.keys() {
            if !HUNK_NUMBERS.iter().any(|allowed| name == allowed) && name != "lines" {
                return Err(request_error(format!(
                    "invalid patch: hunk {i} has unknown member {}",
                    quoted(name)
                )));
            }
        }
        for name in HUNK_NUMBERS {
            let number = hunk_object.get(name).cloned().unwrap_or(JsValue::Undefined);
            if !is_safe_integer(&number) {
                return Err(request_error(format!(
                    "invalid patch: hunk {i} {name} must be an integer"
                )));
            }
        }
        match hunk_object.get("lines") {
            Some(JsValue::Array(lines)) => {
                if !lines.iter().all(|line| matches!(line, JsValue::Str(_))) {
                    return Err(request_error(format!(
                        "invalid patch: hunk {i} lines must be an array of strings"
                    )));
                }
            }
            _ => {
                return Err(request_error(format!(
                    "invalid patch: hunk {i} lines must be an array of strings"
                )))
            }
        }
    }
    Patch::from_value(value)
        .ok_or_else(|| request_error("invalid patch: a patch must be an object"))
}

/// `JSON.stringify(string)`, as the command quotes names in its messages.
fn quoted(value: &JsString) -> String {
    json_stringify(&JsValue::Str(value.clone()))
        .map(|text| text.to_rust_string())
        .unwrap_or_default()
}

/// `Number.isSafeInteger`.
fn is_safe_integer(value: &JsValue) -> bool {
    match value {
        JsValue::Number(n) => {
            n.is_finite() && *n == n.trunc() && n.abs() <= 9_007_199_254_740_991.0
        }
        _ => false,
    }
}

/// A structured patch, or an array of them, as `patchArgument` accepts them; a string
/// too, where the operation allows it.
enum PatchArgument {
    Text(JsString),
    Patch(Box<Patch>),
    Patches(Vec<Patch>),
}

fn patch_argument(value: Option<&JsValue>, parse: bool) -> Result<PatchArgument, JsError> {
    let value = match value {
        None => JsValue::Undefined,
        Some(value) => value.clone(),
    };
    if parse && matches!(value, JsValue::Str(_)) {
        return Ok(PatchArgument::Text(match value {
            JsValue::Str(s) => s,
            _ => unreachable!("checked to be a string"),
        }));
    }
    match value {
        JsValue::Array(items) => {
            let mut patches = Vec::with_capacity(items.len());
            for item in items.iter() {
                patches.push(check_patch(item)?);
            }
            Ok(PatchArgument::Patches(patches))
        }
        JsValue::Object(_) => Ok(PatchArgument::Patch(Box::new(check_patch(&value)?))),
        _ => Err(request_error(if parse {
            "patch must be a string, a patch or an array of patches"
        } else {
            "patch must be a patch or an array of patches"
        })),
    }
}

/// The change objects of a diff, or the format the request asks for: `dmp` or `xml`.
/// `None` is the `undefined` a diff abandoned after `maxEditLength`, which the command
/// reports as `null`.
fn changes<V: Clone>(
    request: &JsObject,
    result: Option<Vec<Change<V>>>,
    value_of: impl Fn(&V) -> JsValue,
) -> Result<JsValue, JsError> {
    let Some(changes) = result else {
        return Ok(JsValue::Null);
    };
    match request.get("format") {
        None | Some(JsValue::Undefined) => Ok(change_objects(&changes, &value_of)),
        Some(JsValue::Str(format)) if format == "changes" => {
            Ok(change_objects(&changes, &value_of))
        }
        Some(JsValue::Str(format)) if format == "dmp" => Ok(dmp_value(&changes, value_of)),
        Some(JsValue::Str(format)) if format == "xml" => {
            Ok(JsValue::Str(convert_changes_to_xml(&changes, &value_of)?))
        }
        format => Err(request_error(format!(
            "unknown format: {}",
            stringify_for_message(&format.cloned().unwrap_or(JsValue::Undefined))
        ))),
    }
}

/// The change objects of a diff, as the command serializes them.
fn change_objects<V>(changes: &[Change<V>], value_of: &impl Fn(&V) -> JsValue) -> JsValue {
    JsValue::array(
        changes
            .iter()
            .map(|change| {
                let mut object = JsObject::new();
                object.define("count", JsValue::Number(change.count as f64));
                object.define("added", JsValue::Bool(change.added));
                object.define("removed", JsValue::Bool(change.removed));
                object.define("value", value_of(&change.value));
                JsValue::object(object)
            })
            .collect(),
    )
}

/// `checkFormat`.
fn check_format(request: &JsObject) -> Result<(), JsError> {
    match request.get("format") {
        None | Some(JsValue::Undefined) => Ok(()),
        Some(JsValue::Str(format)) if format == "changes" || format == "dmp" || format == "xml" => {
            Ok(())
        }
        format => Err(request_error(format!(
            "unknown format: {}",
            stringify_for_message(&format.cloned().unwrap_or(JsValue::Undefined))
        ))),
    }
}

/// `textDiff(diff)`: the shared shape of the text diff operations.
fn text_diff(
    request: &JsObject,
    diff: impl Fn(&JsString, &JsString, &Options) -> Result<Option<Vec<Change<JsString>>>, JsError>,
) -> Result<JsValue, JsError> {
    let old_str = string(request, "old")?;
    let new_str = string(request, "new")?;
    check_format(request)?;
    let options = options(request)?;
    let diff_options = Options::new(options.as_ref());
    let result = diff(old_str, new_str, &diff_options)?;
    changes(request, result, |value: &JsString| {
        JsValue::Str(value.clone())
    })
}

/// The members the two-file patch operations read.
struct TwoFiles {
    old_file_name: Option<JsString>,
    new_file_name: Option<JsString>,
    old: JsString,
    new: JsString,
    old_header: Header,
    new_header: Header,
    options: Option<JsObject>,
}

fn two_files(request: &JsObject) -> Result<TwoFiles, JsError> {
    Ok(TwoFiles {
        old_file_name: optional_string(request, "oldFileName")?.cloned(),
        new_file_name: optional_string(request, "newFileName")?.cloned(),
        old: string(request, "old")?.clone(),
        new: string(request, "new")?.clone(),
        old_header: header(request, "oldHeader")?,
        new_header: header(request, "newHeader")?,
        options: patch_options(request)?,
    })
}

/// The options of the patch creation operations, which read `context` and
/// `headerOptions` besides the line diff options.
fn create_patch_options(options: &Option<JsObject>) -> CreatePatchOptions<'_> {
    let header_options = options
        .as_ref()
        .and_then(|obj| obj.get("headerOptions"))
        .and_then(|value| header_options_value(value).ok())
        .flatten();
    CreatePatchOptions {
        diff_options: Options::new(options.as_ref()),
        context: options.as_ref().and_then(|obj| obj.get("context")),
        header_options,
    }
}

/// The response object of one request, or the error it failed with.
fn handle(request: &JsValue) -> Result<JsValue, JsError> {
    let object = match request {
        JsValue::Object(object) => object,
        _ => return Err(request_error("a request must be a JSON object")),
    };
    let op = match object.get("op") {
        Some(JsValue::Str(op)) => op.clone(),
        _ => {
            return Err(request_error(format!(
                "unknown op: {}",
                stringify_for_message(&object.get("op").cloned().unwrap_or(JsValue::Undefined))
            )))
        }
    };
    let mut response = JsObject::new();
    if op == "diffChars" {
        response.define("changes", text_diff(object, diff_chars)?);
    } else if op == "diffWords" {
        response.define("changes", text_diff(object, diff_words)?);
    } else if op == "diffWordsWithSpace" {
        response.define("changes", text_diff(object, diff_words_with_space)?);
    } else if op == "diffLines" {
        response.define("changes", text_diff(object, diff_lines)?);
    } else if op == "diffTrimmedLines" {
        response.define("changes", text_diff(object, diff_trimmed_lines)?);
    } else if op == "diffSentences" {
        response.define("changes", text_diff(object, diff_sentences)?);
    } else if op == "diffCss" {
        response.define("changes", text_diff(object, diff_css)?);
    } else if op == "diffJson" {
        check_format(object)?;
        let options = options(object)?;
        let result = diff_json(
            &object.get("old").cloned().unwrap_or(JsValue::Undefined),
            &object.get("new").cloned().unwrap_or(JsValue::Undefined),
            &Options::new(options.as_ref()),
        )?;
        response.define(
            "changes",
            changes(object, result, |value: &JsString| {
                JsValue::Str(value.clone())
            })?,
        );
    } else if op == "diffArrays" {
        let old = array(object, "old")?;
        let new = array(object, "new")?;
        check_format(object)?;
        let options = options(object)?;
        let result = diff_arrays(old, new, &Options::new(options.as_ref()))?;
        response.define(
            "changes",
            changes(object, result, |values: &Vec<JsValue>| {
                JsValue::array(values.clone())
            })?,
        );
    } else if op == "canonicalize" {
        let value = canonicalize(&object.get("value").cloned().unwrap_or(JsValue::Undefined))?;
        response.define("value", value);
    } else if op == "structuredPatch" {
        let two = two_files(object)?;
        let options = create_patch_options(&two.options);
        let patch = structured_patch(
            two.old_file_name.as_ref(),
            two.new_file_name.as_ref(),
            &two.old,
            &two.new,
            two.old_header.clone(),
            two.new_header.clone(),
            &options,
        )?;
        response.define(
            "patch",
            match patch {
                Some(patch) => patch.to_value(),
                None => JsValue::Null,
            },
        );
    } else if op == "createTwoFilesPatch" {
        let two = two_files(object)?;
        let options = create_patch_options(&two.options);
        let patch = create_two_files_patch(
            two.old_file_name.as_ref(),
            two.new_file_name.as_ref(),
            &two.old,
            &two.new,
            two.old_header.clone(),
            two.new_header.clone(),
            &options,
        )?;
        response.define(
            "patch",
            match patch {
                Some(patch) => JsValue::Str(patch),
                None => JsValue::Null,
            },
        );
    } else if op == "createPatch" {
        let file_name = optional_string(object, "fileName")?.cloned();
        let old = string(object, "old")?.clone();
        let new = string(object, "new")?.clone();
        let old_header = header(object, "oldHeader")?;
        let new_header = header(object, "newHeader")?;
        let options_obj = patch_options(object)?;
        let options = create_patch_options(&options_obj);
        let patch = create_patch(
            file_name.as_ref(),
            &old,
            &new,
            old_header,
            new_header,
            &options,
        )?;
        response.define(
            "patch",
            match patch {
                Some(patch) => JsValue::Str(patch),
                None => JsValue::Null,
            },
        );
    } else if op == "formatPatch" {
        let patch = patch_argument(object.get("patch"), false)?;
        let header = header_options(object.get("headerOptions"))?;
        response.define("patch", JsValue::Str(format_patches(&patch, header)?));
    } else if op == "parsePatch" {
        let patches = parse_patch(string(object, "patch")?)?;
        response.define(
            "patches",
            JsValue::array(patches.iter().map(Patch::to_value).collect()),
        );
    } else if op == "applyPatch" {
        let source = string(object, "source")?.clone();
        let patch = patch_argument(object.get("patch"), true)?;
        let options = options(object)?;
        let result = apply_patch(
            &source,
            &patch_input(&patch),
            &ApplyPatchOptions {
                options: Options::new(options.as_ref()),
            },
        )?;
        response.define(
            "result",
            match result {
                Some(text) => JsValue::Str(text),
                None => JsValue::Bool(false),
            },
        );
    } else if op == "applyPatches" {
        let (results, error) = apply_patches_operation(object)?;
        response.define("results", results);
        response.define("error", error);
    } else if op == "reversePatch" {
        let patch = patch_argument(object.get("patch"), true)?;
        let reversed = match patch {
            PatchArgument::Text(text) => {
                let patches = parse_patch(&text)?;
                JsValue::array(
                    reverse_patches(&patches)
                        .iter()
                        .map(Patch::to_value)
                        .collect(),
                )
            }
            PatchArgument::Patch(patch) => reverse_patch(&patch).to_value(),
            PatchArgument::Patches(patches) => JsValue::array(
                reverse_patches(&patches)
                    .iter()
                    .map(Patch::to_value)
                    .collect(),
            ),
        };
        response.define("patch", reversed);
    } else {
        return Err(request_error(format!(
            "unknown op: {}",
            json_stringify(&JsValue::Str(op))
                .map(|text| text.to_rust_string())
                .unwrap_or_default()
        )));
    }
    Ok(JsValue::object(response))
}

/// `{"error": {name, message}}`, as the command reports a failed request.
fn error_response(error: &JsError) -> JsValue {
    let mut detail = JsObject::new();
    detail.define("name", JsValue::Str(error.name.clone()));
    detail.define("message", JsValue::Str(error.message.clone()));
    let mut object = JsObject::new();
    object.define("error", JsValue::object(detail));
    JsValue::object(object)
}

/// `formatPatch` of a patch argument.
fn format_patches(
    patch: &PatchArgument,
    header: Option<HeaderOptions>,
) -> Result<JsString, JsError> {
    match patch {
        PatchArgument::Patch(patch) => format_patch(&PatchOrPatches::Patch(patch), header),
        PatchArgument::Patches(patches) => format_patch(&PatchOrPatches::Patches(patches), header),
        // A string is not a patch or an array of patches here; the command's check of
        // the argument rejects it before the library is called.
        PatchArgument::Text(_) => Err(request_error(
            "patch must be a patch or an array of patches",
        )),
    }
}

fn patch_input(patch: &PatchArgument) -> PatchInput<'_> {
    match patch {
        PatchArgument::Text(text) => PatchInput::Text(text),
        PatchArgument::Patch(patch) => PatchInput::Patch(patch),
        PatchArgument::Patches(patches) => PatchInput::Patches(patches),
    }
}

/// `applyPatches`: applies each patch to the file the `files` member of the request
/// names, reporting each result and the error that stopped the process, if any.
fn apply_patches_operation(request: &JsObject) -> Result<(JsValue, JsValue), JsError> {
    let patch = match request.get("patch") {
        Some(JsValue::Str(text)) => PatchArgument::Text(text.clone()),
        Some(JsValue::Array(items)) => {
            let mut patches = Vec::with_capacity(items.len());
            for item in items.iter() {
                patches.push(check_patch(item)?);
            }
            PatchArgument::Patches(patches)
        }
        _ => {
            return Err(request_error(
                "patch must be a string or an array of patches",
            ))
        }
    };
    let files = match request.get("files") {
        Some(JsValue::Object(files)) => files,
        _ => return Err(request_error("files must be an object of strings")),
    };
    if !files
        .entries()
        .iter()
        .all(|(_, value)| matches!(value, JsValue::Str(_)))
    {
        return Err(request_error("files must be an object of strings"));
    }
    let options = options(request)?;
    let apply_options = ApplyPatchOptions {
        options: Options::new(options.as_ref()),
    };

    let outcome = apply_patches(
        &patch_input(&patch),
        &apply_options,
        &mut |index: &Patch| -> Result<JsString, JsError> {
            // loadFile: the file named by index.oldFileName, or an error.
            match &index.old_file_name {
                Some(name) if files.has_key(name) => Ok(files
                    .get_by_key(name)
                    .and_then(|value| value.as_str())
                    .cloned()
                    .expect("checked to be a string")),
                name => Err(JsError::error(format!(
                    "no such file: {}",
                    json_stringify(&match name {
                        Some(name) => JsValue::Str(name.clone()),
                        None => JsValue::Null,
                    })
                    .map(|text| text.to_rust_string())
                    .unwrap_or_default()
                ))),
            }
        },
    )?;
    let results = JsValue::array(
        outcome
            .results
            .iter()
            .map(|result| {
                let mut object = JsObject::new();
                object.define(
                    "oldFileName",
                    match &result.old_file_name {
                        Some(name) => JsValue::Str(name.clone()),
                        None => JsValue::Null,
                    },
                );
                object.define(
                    "newFileName",
                    match &result.new_file_name {
                        Some(name) => JsValue::Str(name.clone()),
                        None => JsValue::Null,
                    },
                );
                object.define(
                    "content",
                    match &result.content {
                        Some(content) => JsValue::Str(content.clone()),
                        None => JsValue::Bool(false),
                    },
                );
                JsValue::object(object)
            })
            .collect(),
    );
    // `complete(err)`: the error it reports, or null.
    let error = match outcome.error {
        None => JsValue::Null,
        Some(error) => {
            let mut detail = JsObject::new();
            detail.define("name", JsValue::Str(error.name.clone()));
            detail.define("message", JsValue::Str(error.message.clone()));
            JsValue::object(detail)
        }
    };
    Ok((results, error))
}

/// Reads all of standard input, decoding it as UTF-8 as the command's runtime does
/// (where a byte order mark is kept).
fn read_input() -> Vec<u16> {
    let mut bytes = Vec::new();
    std::io::stdin()
        .read_to_end(&mut bytes)
        .expect("standard input can be read");
    crate::js::unicode::decode_utf8_keep_bom(&bytes)
}

/// Runs the command. Returns the exit status.
pub fn run() -> i32 {
    let args: Vec<String> = std::env::args().collect();
    if args.len() > 1 {
        eprint!("{USAGE}");
        return 2;
    }
    let input = read_input();
    let mut failed = false;
    let mut output = String::new();
    for line in split_lines(&input) {
        if line.is_empty() {
            continue;
        }
        let source = JsString::from_units(line);
        let response = match json_parse(&source) {
            Ok(request) => handle(&request),
            Err(error) => Err(error),
        };
        let response = match response {
            Ok(response) => response,
            Err(error) => {
                failed = true;
                error_response(&error)
            }
        };
        output.push_str(
            &json_stringify(&response)
                .map(|text| text.to_rust_string())
                .unwrap_or_default(),
        );
        output.push('\n');
    }
    let mut stdout = std::io::stdout();
    let _ = stdout.write_all(output.as_bytes());
    let _ = stdout.flush();
    if failed {
        1
    } else {
        0
    }
}

/// Splits the input at every `\n`, as `String.prototype.split('\n')` does.
fn split_lines(units: &[u16]) -> Vec<Vec<u16>> {
    let mut lines = Vec::new();
    let mut start = 0;
    for (i, &unit) in units.iter().enumerate() {
        if unit == 0x0A {
            lines.push(units[start..i].to_vec());
            start = i + 1;
        }
    }
    lines.push(units[start..].to_vec());
    lines
}
