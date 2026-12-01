// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! The `jsdiff` command: one JSON request per line of standard input, one JSON response per line
//! of standard output.
//!
//! A request is a JSON object with an `op` member naming the operation and the members that
//! operation reads; any other member is ignored, and an absent member is `undefined`.
//!
//! ```text
//! op                   reads                                   response
//! diffChars            old, new (strings), options, format     {"changes": CHANGES}
//! diffWords            the same                                {"changes": CHANGES}
//! diffWordsWithSpace   the same                                {"changes": CHANGES}
//! diffLines            the same                                {"changes": CHANGES}
//! diffTrimmedLines     the same                                {"changes": CHANGES}
//! diffSentences        the same                                {"changes": CHANGES}
//! diffCss              the same                                {"changes": CHANGES}
//! diffJson             old, new (any values), options, format  {"changes": CHANGES}
//! diffArrays           old, new (arrays), options, format      {"changes": CHANGES}
//! canonicalize         value (any value)                       {"value": ...}
//! structuredPatch      oldFileName, newFileName, old, new,     {"patch": ... or null}
//!                      oldHeader, newHeader, options
//! createTwoFilesPatch  the same                                {"patch": ... or null}
//! createPatch          fileName, old, new, oldHeader,          {"patch": ... or null}
//!                      newHeader, options
//! formatPatch          patch (a patch or an array of them),    {"patch": text}
//!                      headerOptions
//! parsePatch           patch (string)                          {"patches": [...]}
//! applyPatch           source (string), patch, options         {"result": text or false}
//! applyPatches         patch, files (object of strings),       {"results": [...],
//!                      options                                  "error": ... or null}
//! reversePatch         patch                                   {"patch": ...}
//! ```
//!
//! A request that fails is answered with `{"error": {"name": ..., "message": ...}}`, and the exit
//! status is 1 when at least one request failed.

use crate::convert::dmp::convert_changes_to_dmp;
use crate::convert::xml::convert_changes_to_xml;
use crate::diff::array::diff_arrays;
use crate::diff::base::Change;
use crate::diff::character::diff_chars;
use crate::diff::css::diff_css;
use crate::diff::json::{canonicalize, diff_json};
use crate::diff::line::{diff_lines, diff_trimmed_lines};
use crate::diff::sentence::diff_sentences;
use crate::diff::word::{diff_words, diff_words_with_space};
use crate::js::error::{ErrorName, JsError, JsResult};
use crate::js::json::{parse, quote, stringify_compact};
use crate::js::number::is_safe_integer;
use crate::js::string::JsStr;
use crate::js::value::{JsObject, Value};
use crate::options::Options;
use crate::patch::apply::{apply_patch, apply_patches, PatchResult, PatchesHandler};
use crate::patch::create::{
    create_patch, create_two_files_patch, format_patch, format_patches, header_options_from_value,
    structured_patch,
};
use crate::patch::parse::parse_patch;
use crate::patch::reverse::{reverse_patch, reverse_patches};
use crate::patch::{Hunk, HunkKeyOrder, Member, Patch, PatchKey};

pub const USAGE: &str = concat!(
    "usage: jsdiff < requests.jsonl\n",
    "\n",
    "Reads one JSON request per line on standard input and writes one JSON response per line.\n",
    "Request: {\"op\":NAME,...}; operations: diffChars, diffWords, diffWordsWithSpace, diffLines, diffTrimmedLines,\n",
    "diffSentences, diffCss, diffJson, diffArrays, canonicalize, structuredPatch, createTwoFilesPatch, createPatch,\n",
    "formatPatch, parsePatch, applyPatch, applyPatches, reversePatch.\n",
);

/// What the command writes and the status it exits with.
pub struct Output {
    pub stdout: Vec<u8>,
    pub stderr: Vec<u8>,
    pub status: i32,
}

/// Runs the command on the given arguments and standard input.
pub fn run(arguments: &[String], input: &[u8]) -> Output {
    if !arguments.is_empty() {
        return Output {
            stdout: Vec::new(),
            stderr: USAGE.as_bytes().to_vec(),
            status: 2,
        };
    }

    let input = JsStr::from_utf8_lossy(input);
    let mut failed = false;
    let mut stdout = Vec::new();
    for line in split_on_newlines(&input) {
        if line.is_empty() {
            continue;
        }
        // Serializing the response is part of answering the request, and may fail for a response
        // that carries a deeply nested value.
        let answered = parse(&line)
            .and_then(handle)
            .and_then(|response| stringify_compact(&response));
        let serialized = match answered {
            Ok(serialized) => serialized.unwrap_or_default(),
            Err(error) => {
                failed = true;
                serialize_error(&error)
            }
        };
        stdout.extend_from_slice(&serialized.to_utf8());
        stdout.push(b'\n');
    }

    Output {
        stdout,
        stderr: Vec::new(),
        status: i32::from(failed),
    }
}

fn split_on_newlines(text: &JsStr) -> Vec<JsStr> {
    let mut lines = Vec::new();
    let mut start = 0;
    for (index, &unit) in text.units().iter().enumerate() {
        if unit == 0x0a {
            lines.push(text.slice(start, index));
            start = index + 1;
        }
    }
    lines.push(text.from_index(start));
    lines
}

/// The response line for a request that failed. An error response holds nothing but two strings,
/// so serializing it always succeeds.
fn serialize_error(error: &JsError) -> JsStr {
    stringify_compact(&error_response(error))
        .ok()
        .flatten()
        .unwrap_or_default()
}

fn error_response(error: &JsError) -> Value {
    object(vec![(
        "error",
        object(vec![
            ("name", Value::string(error.name.as_str())),
            ("message", Value::String(error.message.clone())),
        ]),
    )])
}

fn object(entries: Vec<(&str, Value)>) -> Value {
    let mut object = JsObject::new();
    for (name, value) in entries {
        object.define(JsStr::from(name), value);
    }
    Value::Object(object)
}

fn request_error(message: impl Into<JsStr>) -> JsError {
    JsError::new(ErrorName::Request, message)
}

fn is_object(value: &Value) -> bool {
    matches!(value, Value::Object(_))
}

fn handle(request: Value) -> JsResult<Value> {
    let Some(request) = request.as_object() else {
        return Err(request_error("a request must be a JSON object"));
    };
    let op = request.get("op");
    let name = op
        .as_string()
        .map(|name| name.to_rust_string())
        .unwrap_or_default();
    match name.as_str() {
        "diffChars" => text_diff(request, diff_chars),
        "diffWords" => text_diff(request, diff_words),
        "diffWordsWithSpace" => text_diff(request, diff_words_with_space),
        "diffLines" => text_diff(request, diff_lines),
        "diffTrimmedLines" => text_diff(request, diff_trimmed_lines),
        "diffSentences" => text_diff(request, diff_sentences),
        "diffCss" => text_diff(request, diff_css),
        "diffJson" => op_diff_json(request),
        "diffArrays" => op_diff_arrays(request),
        "canonicalize" => Ok(object(vec![("value", canonicalize(request.get("value"))?)])),
        "structuredPatch" => op_structured_patch(request),
        "createTwoFilesPatch" => op_create_two_files_patch(request),
        "createPatch" => op_create_patch(request),
        "formatPatch" => op_format_patch(request),
        "parsePatch" => op_parse_patch(request),
        "applyPatch" => op_apply_patch(request),
        "applyPatches" => op_apply_patches(request),
        "reversePatch" => op_reverse_patch(request),
        _ => {
            let mut message = JsStr::from("unknown op: ");
            match stringify_compact(op)? {
                Some(text) => message.push(&text),
                None => message.push_str("undefined"),
            }
            Err(request_error(message))
        }
    }
}

const DROPPED_OPTIONS: [&str; 9] = [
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

/// The `options` member of a request: a copy without the members a JSON request cannot carry.
fn options_of(request: &JsObject) -> JsResult<Options> {
    let value = request.get("options");
    if value.is_undefined() {
        return Ok(Options::new());
    }
    if !is_object(value) {
        return Err(request_error("options must be an object"));
    }
    let mut copy = JsObject::new();
    for (name, value) in value
        .as_object()
        .map(|object| object.own_entries())
        .unwrap_or_default()
    {
        if !DROPPED_OPTIONS.contains(&name.to_rust_string().as_str()) {
            copy.define(name.clone(), value.clone());
        }
    }
    Ok(Options::from_object(copy))
}

/// The options of a patch-creating operation, with its `headerOptions` converted.
fn patch_options_of(request: &JsObject) -> JsResult<Options> {
    let mut copy = options_of(request)?;
    if copy.has("headerOptions") {
        let converted = header_options_value(copy.get("headerOptions"))?;
        copy.set("headerOptions", converted);
    }
    Ok(copy)
}

/// `headerOptions`: an object, one of the names of the library's constants, or nothing.
fn header_options_value(value: &Value) -> JsResult<Value> {
    if value.is_nullish() {
        return Ok(Value::Undefined);
    }
    if let Some(name) = value.as_string() {
        let flags = match name.to_rust_string().as_str() {
            "INCLUDE_HEADERS" => Some([true, true, true]),
            "FILE_HEADERS_ONLY" => Some([false, false, true]),
            "OMIT_HEADERS" => Some([false, false, false]),
            _ => None,
        };
        if let Some([index, underline, file_headers]) = flags {
            return Ok(object(vec![
                ("includeIndex", Value::Bool(index)),
                ("includeUnderline", Value::Bool(underline)),
                ("includeFileHeaders", Value::Bool(file_headers)),
            ]));
        }
    }
    if is_object(value) {
        return Ok(value.clone());
    }
    Err(request_error(
        "headerOptions must be an object or a constant name",
    ))
}

fn string_member(request: &JsObject, member: &str) -> JsResult<JsStr> {
    match request.get(member).as_string() {
        Some(text) => Ok(text.clone()),
        None => Err(request_error(format!("{member} must be a string"))),
    }
}

fn optional_string_member(request: &JsObject, member: &str) -> JsResult<Option<JsStr>> {
    match request.get(member) {
        Value::Undefined => Ok(None),
        Value::String(text) => Ok(Some(text.clone())),
        _ => Err(request_error(format!("{member} must be a string"))),
    }
}

fn header_member(request: &JsObject, member: &str) -> JsResult<Value> {
    match request.get(member) {
        value @ (Value::Undefined | Value::Null | Value::String(_)) => Ok(value.clone()),
        _ => Err(request_error(format!("{member} must be a string or null"))),
    }
}

fn array_member(request: &JsObject, member: &str) -> JsResult<Vec<Value>> {
    match request.get(member).as_array() {
        Some(items) => Ok(items.clone()),
        None => Err(request_error(format!("{member} must be an array"))),
    }
}

const PATCH_STRINGS: [(&str, PatchKey); 7] = [
    ("oldFileName", PatchKey::OldFileName),
    ("newFileName", PatchKey::NewFileName),
    ("oldHeader", PatchKey::OldHeader),
    ("newHeader", PatchKey::NewHeader),
    ("index", PatchKey::Index),
    ("oldMode", PatchKey::OldMode),
    ("newMode", PatchKey::NewMode),
];
const PATCH_BOOLEANS: [(&str, PatchKey); 6] = [
    ("isGit", PatchKey::IsGit),
    ("isRename", PatchKey::IsRename),
    ("isCopy", PatchKey::IsCopy),
    ("isCreate", PatchKey::IsCreate),
    ("isDelete", PatchKey::IsDelete),
    ("isBinary", PatchKey::IsBinary),
];
const HUNK_NUMBERS: [&str; 4] = ["oldStart", "oldLines", "newStart", "newLines"];

fn invalid_patch(reason: impl Into<JsStr>) -> JsError {
    let mut message = JsStr::from("invalid patch: ");
    message.push(&reason.into());
    request_error(message)
}

/// Checks one patch of a request and translates it; the reasons are the error messages after
/// "invalid patch: ".
fn check_patch(value: &Value) -> JsResult<Patch> {
    let Some(object) = value.as_object() else {
        return Err(invalid_patch("a patch must be an object"));
    };
    let Some(hunks) = object.get("hunks").as_array() else {
        return Err(invalid_patch("hunks must be an array"));
    };

    let mut patch = Patch::new();
    for (name, value) in object.own_entries() {
        let name_text = name.to_rust_string();
        if name_text == "hunks" {
            patch.set_hunks(Vec::new());
            continue;
        }
        if let Some((_, key)) = PATCH_STRINGS
            .iter()
            .find(|(member, _)| *member == name_text)
        {
            match value.as_string() {
                Some(text) => patch.set_str(*key, text.clone()),
                None => {
                    return Err(invalid_patch(format!("{name_text} must be a string")));
                }
            }
        } else if let Some((_, key)) = PATCH_BOOLEANS
            .iter()
            .find(|(member, _)| *member == name_text)
        {
            match value.as_bool() {
                Some(flag) => patch.set_flag(*key, flag),
                None => {
                    return Err(invalid_patch(format!("{name_text} must be a boolean")));
                }
            }
        } else {
            let mut reason = JsStr::from("unknown member ");
            reason.push(&quote(name));
            return Err(invalid_patch(reason));
        }
    }

    let mut parsed_hunks = Vec::with_capacity(hunks.len());
    for (position, hunk) in hunks.iter().enumerate() {
        let Some(hunk) = hunk.as_object() else {
            return Err(invalid_patch(format!("hunk {position} must be an object")));
        };
        for (name, _) in hunk.own_entries() {
            let name_text = name.to_rust_string();
            if !HUNK_NUMBERS.contains(&name_text.as_str()) && name_text != "lines" {
                let mut reason = JsStr::from(format!("hunk {position} has unknown member "));
                reason.push(&quote(name));
                return Err(invalid_patch(reason));
            }
        }
        let mut numbers = [0.0f64; 4];
        for (slot, name) in HUNK_NUMBERS.iter().enumerate() {
            match hunk.get(name).as_number() {
                Some(number) if is_safe_integer(number) => numbers[slot] = number,
                _ => {
                    return Err(invalid_patch(format!(
                        "hunk {position} {name} must be an integer"
                    )));
                }
            }
        }
        let lines = match hunk.get("lines").as_array() {
            Some(lines) if lines.iter().all(|line| line.as_string().is_some()) => lines
                .iter()
                .filter_map(|line| line.as_string().cloned())
                .collect::<Vec<JsStr>>(),
            _ => {
                return Err(invalid_patch(format!(
                    "hunk {position} lines must be an array of strings"
                )));
            }
        };
        parsed_hunks.push(Hunk::new(
            numbers[0], numbers[1], numbers[2], numbers[3], lines,
        ));
    }
    patch.set_hunks(parsed_hunks);

    Ok(patch)
}

/// A patch or an array of patches. Which it is decides the shape of some of the responses.
enum Patches {
    One(Patch),
    Many(Vec<Patch>),
}

impl Patches {
    fn as_slice(&self) -> &[Patch] {
        match self {
            Patches::One(patch) => std::slice::from_ref(patch),
            Patches::Many(patches) => patches,
        }
    }
}

/// The `patch` member of a request. `text_allowed` is for the operations that also take unified
/// diff text, which is only there to word the error the same way; a string is handled by the
/// caller.
fn patch_argument(value: &Value, text_allowed: bool) -> JsResult<Patches> {
    if let Some(items) = value.as_array() {
        let patches = items
            .iter()
            .map(check_patch)
            .collect::<JsResult<Vec<Patch>>>()?;
        return Ok(Patches::Many(patches));
    }
    if !is_object(value) {
        return Err(request_error(if text_allowed {
            "patch must be a string, a patch or an array of patches"
        } else {
            "patch must be a patch or an array of patches"
        }));
    }
    Ok(Patches::One(check_patch(value)?))
}

fn check_format(request: &JsObject) -> JsResult<()> {
    let format = request.get("format");
    let known = match format {
        Value::Undefined => true,
        Value::String(ref text) => *text == "changes" || *text == "dmp" || *text == "xml",
        _ => false,
    };
    if known {
        return Ok(());
    }
    let mut message = JsStr::from("unknown format: ");
    match stringify_compact(format)? {
        Some(text) => message.push(&text),
        None => message.push_str("undefined"),
    }
    Err(request_error(message))
}

/// `CHANGES(result)`: the change objects, or their diff-match-patch or XML form.
fn changes_response(request: &JsObject, result: Option<Vec<Change<JsStr>>>) -> JsResult<Value> {
    let Some(changes) = result else {
        return Ok(Value::Null);
    };
    let format = request.get("format");
    let format = format
        .as_string()
        .map(|text| text.to_rust_string())
        .unwrap_or_default();
    match format.as_str() {
        "dmp" => Ok(Value::Array(
            convert_changes_to_dmp(&changes)
                .into_iter()
                .map(|change| {
                    Value::Array(vec![
                        Value::Number(f64::from(change.operation)),
                        Value::String(change.value),
                    ])
                })
                .collect(),
        )),
        "xml" => Ok(Value::String(convert_changes_to_xml(&changes))),
        _ => Ok(Value::Array(changes.iter().map(change_to_value).collect())),
    }
}

fn change_to_value(change: &Change<JsStr>) -> Value {
    object(vec![
        ("count", Value::Number(change.count)),
        ("added", Value::Bool(change.added)),
        ("removed", Value::Bool(change.removed)),
        ("value", Value::String(change.value.clone())),
    ])
}

fn array_changes_response(
    request: &JsObject,
    result: Option<Vec<Change<Vec<Value>>>>,
) -> JsResult<Value> {
    let Some(changes) = result else {
        return Ok(Value::Null);
    };
    let format = request.get("format");
    let format = format
        .as_string()
        .map(|text| text.to_rust_string())
        .unwrap_or_default();
    match format.as_str() {
        "dmp" => Ok(Value::Array(
            convert_changes_to_dmp(&changes)
                .into_iter()
                .map(|change| {
                    Value::Array(vec![
                        Value::Number(f64::from(change.operation)),
                        Value::Array(change.value),
                    ])
                })
                .collect(),
        )),
        // `convertChangesToXML` escapes each value with `String.prototype.replace`, which an
        // array value does not have.
        "xml" if !changes.is_empty() => Err(JsError::not_a_function("n.replace")),
        "xml" => Ok(Value::String(JsStr::new())),
        _ => Ok(Value::Array(
            changes
                .iter()
                .map(|change| {
                    object(vec![
                        ("count", Value::Number(change.count)),
                        ("added", Value::Bool(change.added)),
                        ("removed", Value::Bool(change.removed)),
                        ("value", Value::Array(change.value.clone())),
                    ])
                })
                .collect(),
        )),
    }
}

type TextDiff = fn(&JsStr, &JsStr, &Options) -> JsResult<Option<Vec<Change<JsStr>>>>;

fn text_diff(request: &JsObject, diff: TextDiff) -> JsResult<Value> {
    let old_str = string_member(request, "old")?;
    let new_str = string_member(request, "new")?;
    check_format(request)?;
    let options = options_of(request)?;
    let result = diff(&old_str, &new_str, &options)?;
    Ok(object(vec![(
        "changes",
        changes_response(request, result)?,
    )]))
}

fn op_diff_json(request: &JsObject) -> JsResult<Value> {
    check_format(request)?;
    let options = options_of(request)?;
    let result = diff_json(request.get("old"), request.get("new"), &options)?;
    Ok(object(vec![(
        "changes",
        changes_response(request, result)?,
    )]))
}

fn op_diff_arrays(request: &JsObject) -> JsResult<Value> {
    let old_arr = array_member(request, "old")?;
    let new_arr = array_member(request, "new")?;
    check_format(request)?;
    let options = options_of(request)?;
    let result = diff_arrays(&old_arr, &new_arr, &options)?;
    Ok(object(vec![(
        "changes",
        array_changes_response(request, result)?,
    )]))
}

struct TwoFiles {
    old_file_name: Option<JsStr>,
    new_file_name: Option<JsStr>,
    old_str: JsStr,
    new_str: JsStr,
    old_header: Value,
    new_header: Value,
    options: Options,
}

fn two_files(request: &JsObject) -> JsResult<TwoFiles> {
    Ok(TwoFiles {
        old_file_name: optional_string_member(request, "oldFileName")?,
        new_file_name: optional_string_member(request, "newFileName")?,
        old_str: string_member(request, "old")?,
        new_str: string_member(request, "new")?,
        old_header: header_member(request, "oldHeader")?,
        new_header: header_member(request, "newHeader")?,
        options: patch_options_of(request)?,
    })
}

fn op_structured_patch(request: &JsObject) -> JsResult<Value> {
    let mut arguments = two_files(request)?;
    let patch = structured_patch(
        arguments.old_file_name.as_ref(),
        arguments.new_file_name.as_ref(),
        &arguments.old_str,
        &arguments.new_str,
        &arguments.old_header,
        &arguments.new_header,
        &mut arguments.options,
    )?;
    Ok(object(vec![(
        "patch",
        patch
            .map(|patch| patch_to_value(&patch))
            .unwrap_or(Value::Null),
    )]))
}

fn op_create_two_files_patch(request: &JsObject) -> JsResult<Value> {
    let mut arguments = two_files(request)?;
    let patch = create_two_files_patch(
        arguments.old_file_name.as_ref(),
        arguments.new_file_name.as_ref(),
        &arguments.old_str,
        &arguments.new_str,
        &arguments.old_header,
        &arguments.new_header,
        &mut arguments.options,
    )?;
    Ok(object(vec![(
        "patch",
        patch.map(Value::String).unwrap_or(Value::Null),
    )]))
}

fn op_create_patch(request: &JsObject) -> JsResult<Value> {
    let file_name = optional_string_member(request, "fileName")?;
    let old_str = string_member(request, "old")?;
    let new_str = string_member(request, "new")?;
    let old_header = header_member(request, "oldHeader")?;
    let new_header = header_member(request, "newHeader")?;
    let mut options = patch_options_of(request)?;
    let patch = create_patch(
        file_name.as_ref(),
        &old_str,
        &new_str,
        &old_header,
        &new_header,
        &mut options,
    )?;
    Ok(object(vec![(
        "patch",
        patch.map(Value::String).unwrap_or(Value::Null),
    )]))
}

fn op_format_patch(request: &JsObject) -> JsResult<Value> {
    let patch = patch_argument(request.get("patch"), false)?;
    let header_options =
        header_options_from_value(&header_options_value(request.get("headerOptions"))?);
    let formatted = match &patch {
        Patches::Many(patches) => format_patches(patches, header_options)?,
        Patches::One(patch) => format_patch(patch, header_options)?,
    };
    Ok(object(vec![("patch", Value::String(formatted))]))
}

fn op_parse_patch(request: &JsObject) -> JsResult<Value> {
    let text = string_member(request, "patch")?;
    let patches = parse_patch(&text)?;
    Ok(object(vec![(
        "patches",
        Value::Array(patches.iter().map(patch_to_value).collect()),
    )]))
}

fn op_apply_patch(request: &JsObject) -> JsResult<Value> {
    let source = string_member(request, "source")?;
    let text = request.get("patch").as_string().cloned();
    let patch = match &text {
        Some(_) => None,
        None => Some(patch_argument(request.get("patch"), true)?),
    };
    let options = options_of(request)?;
    let patches = match (&text, &patch) {
        (Some(text), _) => parse_patch(text)?,
        (None, Some(patch)) => patch.as_slice().to_vec(),
        (None, None) => Vec::new(),
    };
    let result = apply_patch(&source, &patches, &options)?;
    Ok(object(vec![("result", patch_result_to_value(&result))]))
}

fn patch_result_to_value(result: &PatchResult) -> Value {
    match result {
        Some(text) => Value::String(text.clone()),
        None => Value::Bool(false),
    }
}

/// The `loadFile`, `patched` and `complete` callbacks the command gives `applyPatches`.
struct Files<'a> {
    files: &'a JsObject,
    results: Vec<Value>,
    error: Option<JsError>,
}

impl PatchesHandler for Files<'_> {
    fn load_file(&mut self, index: &Patch) -> Result<JsStr, JsError> {
        let name = index.get(PatchKey::OldFileName);
        if let Member::Str(name) = name {
            if self.files.has_own(&name.to_rust_string()) {
                if let Some(content) = self.files.get_js(name).as_string() {
                    return Ok(content.clone());
                }
            }
        }
        let mut message = JsStr::from("no such file: ");
        match name {
            Member::Str(name) => message.push(&quote(name)),
            _ => message.push_str("null"),
        }
        Err(JsError::error(message))
    }

    fn patched(&mut self, index: &Patch, content: &PatchResult) -> Result<(), JsError> {
        let name = |key: PatchKey| match index.get(key) {
            Member::Str(name) => Value::String(name.clone()),
            _ => Value::Null,
        };
        self.results.push(object(vec![
            ("oldFileName", name(PatchKey::OldFileName)),
            ("newFileName", name(PatchKey::NewFileName)),
            ("content", patch_result_to_value(content)),
        ]));
        Ok(())
    }

    fn complete(&mut self, error: Option<JsError>) {
        self.error = error;
    }
}

fn op_apply_patches(request: &JsObject) -> JsResult<Value> {
    let patch = request.get("patch");
    let patches = if let Some(text) = patch.as_string() {
        parse_patch(text)?
    } else if let Some(items) = patch.as_array() {
        items
            .iter()
            .map(check_patch)
            .collect::<JsResult<Vec<Patch>>>()?
    } else {
        return Err(request_error(
            "patch must be a string or an array of patches",
        ));
    };

    let files = request.get("files");
    let files = match files.as_object() {
        Some(object)
            if object
                .own_entries()
                .iter()
                .all(|(_, value)| value.as_string().is_some()) =>
        {
            object
        }
        _ => return Err(request_error("files must be an object of strings")),
    };

    let options = options_of(request)?;
    let mut handler = Files {
        files,
        results: Vec::new(),
        error: None,
    };
    apply_patches(&patches, &mut handler, &options)?;
    Ok(object(vec![
        ("results", Value::Array(handler.results)),
        (
            "error",
            match &handler.error {
                Some(error) => object(vec![
                    ("name", Value::string(error.name.as_str())),
                    ("message", Value::String(error.message.clone())),
                ]),
                None => Value::Null,
            },
        ),
    ]))
}

fn op_reverse_patch(request: &JsObject) -> JsResult<Value> {
    let reversed = match request.get("patch").as_string() {
        Some(text) => Value::Array(
            reverse_patches(&parse_patch(text)?)
                .iter()
                .map(patch_to_value)
                .collect(),
        ),
        None => match patch_argument(request.get("patch"), true)? {
            Patches::Many(patches) => Value::Array(
                reverse_patches(&patches)
                    .iter()
                    .map(patch_to_value)
                    .collect(),
            ),
            Patches::One(patch) => patch_to_value(&reverse_patch(&patch)),
        },
    };
    Ok(object(vec![("patch", reversed)]))
}

/// A structured patch as JSON, with its members in the order they were set.
fn patch_to_value(patch: &Patch) -> Value {
    let mut result = JsObject::new();
    for (key, member) in patch.members() {
        let value = match member {
            Member::Undefined => Value::Undefined,
            Member::Null => Value::Null,
            Member::Str(text) => Value::String(text.clone()),
            Member::Flag(flag) => Value::Bool(*flag),
            Member::Hunks(hunks) => Value::Array(hunks.iter().map(hunk_to_value).collect()),
        };
        result.define(JsStr::from(key.name()), value);
    }
    Value::Object(result)
}

fn hunk_to_value(hunk: &Hunk) -> Value {
    let old_start = ("oldStart", Value::Number(hunk.old_start));
    let old_lines = ("oldLines", Value::Number(hunk.old_lines));
    let new_start = ("newStart", Value::Number(hunk.new_start));
    let new_lines = ("newLines", Value::Number(hunk.new_lines));
    let lines = (
        "lines",
        Value::Array(
            hunk.lines
                .iter()
                .map(|line| Value::String(line.clone()))
                .collect(),
        ),
    );
    object(match hunk.key_order {
        HunkKeyOrder::Standard => vec![old_start, old_lines, new_start, new_lines, lines],
        HunkKeyOrder::Reversed => vec![old_lines, old_start, new_lines, new_start, lines],
    })
}
