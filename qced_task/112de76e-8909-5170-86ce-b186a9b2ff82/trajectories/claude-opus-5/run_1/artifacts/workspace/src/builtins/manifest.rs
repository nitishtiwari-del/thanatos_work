/*
Copyright 2017 Google Inc. All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

//! The manifestation functions of the standard library: JSON with custom
//! formatting, TOML and YAML.

use crate::gofmt;
use crate::interpreter::{unparse_number, unparse_string, Interpreter};
use crate::value::*;

/// Formats a list of path elements like Go's `%v`/`%s` verbs do for a string
/// slice.
fn format_path(path: &[String]) -> String {
    format!("[{}]", path.join(" "))
}

fn path_with(path: &[String], tail: String) -> Vec<String> {
    let mut result = Vec::with_capacity(path.len() + 1);
    result.extend_from_slice(path);
    result.push(tail);
    result
}

/// Encodes a value as JSON like Go's `encoding/json` package does with HTML
/// escaping disabled.
fn json_encode_string(s: &str) -> String {
    let mut out = String::with_capacity(s.len() + 2);
    out.push('"');
    for c in s.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            // Everything below 0x20 that has no shorthand escape.
            c if (c as u32) < 0x20 => out.push_str(&format!("\\u{:04x}", c as u32)),
            // U+2028 and U+2029 are escaped because they are not valid in
            // JavaScript strings.
            '\u{2028}' => out.push_str("\\u2028"),
            '\u{2029}' => out.push_str("\\u2029"),
            c => out.push(c),
        }
    }
    out.push('"');
    out
}

/// Escapes a string as a JSON string, as used for YAML keys.
pub fn escape_string_json(s: &str) -> String {
    let mut res = String::from("\"");

    for c in s.chars() {
        // Escape specific characters, rendering non-ASCII ones as \uXXXX,
        // appending remaining characters as is.
        match c {
            '"' => res.push_str("\\\""),
            '\\' => res.push_str("\\\\"),
            '\u{8}' => res.push_str("\\b"),
            '\u{c}' => res.push_str("\\f"),
            '\n' => res.push_str("\\n"),
            '\r' => res.push_str("\\r"),
            '\t' => res.push_str("\\t"),
            c if (c as u32) < 32 || (127..=159).contains(&(c as u32)) => {
                res.push_str(&format!("\\u{:04x}", c as u32))
            }
            c => res.push(c),
        }
    }

    res.push('"');
    res
}

// JSON
// -------------------------------------

/// We have a very similar logic in the interpreter's manifestation code; these
/// should ideally be unified.  For backwards compatibility reasons, we are
/// manually marshalling to JSON so we can control formatting.
pub fn builtin_manifest_json_ex(
    i: &mut Interpreter,
    arguments: Vec<Option<Value>>,
) -> EvalResult<Value> {
    let val = arguments[0]
        .clone()
        .expect("manifestJsonEx without a value");
    let vindent = i.get_string(
        arguments[1]
            .as_ref()
            .expect("manifestJsonEx without an indent"),
    )?;
    let vnewline = i.get_string(
        arguments[2]
            .as_ref()
            .expect("manifestJsonEx without a newline"),
    )?;
    let vkv_sep = i.get_string(
        arguments[3]
            .as_ref()
            .expect("manifestJsonEx without a key/value separator"),
    )?;

    let sindent = vindent.to_string_value();
    let newline = vnewline.to_string_value();
    let kv_sep = vkv_sep.to_string_value();

    let depth = i.max_stack();
    let final_string = manifest_json_ex_aux(i, &val, &[], "", &sindent, &newline, &kv_sep, depth)?;

    Ok(Value::str(&final_string))
}

#[allow(clippy::too_many_arguments)]
fn manifest_json_ex_aux(
    i: &mut Interpreter,
    ov: &Value,
    path: &[String],
    cindent: &str,
    sindent: &str,
    newline: &str,
    kv_sep: &str,
    depth: usize,
) -> EvalResult<String> {
    if depth == 0 {
        return Err(i.error("max manifest depth exceeded, possible infinite recursion"));
    }

    match ov {
        Value::Null => Ok("null".to_string()),
        Value::Str(v) => Ok(json_encode_string(&v.to_string_value())),
        Value::Number(v) => Ok(gofmt::format_float_no_exponent(*v)),
        Value::Boolean(v) => Ok(if *v { "true" } else { "false" }.to_string()),
        Value::Func(_) => Err(i.error(format!(
            "tried to manifest function at {}",
            format_path(path)
        ))),
        Value::Array(v) => {
            let new_indent = format!("{}{}", cindent, sindent);
            let mut lines = format!("[{}", newline);

            let mut array_lines = Vec::with_capacity(v.len());
            for (a_i, c_thunk) in v.elements.iter().enumerate() {
                let c_tv = c_thunk.get_value(i)?;
                let new_path = path_with(path, a_i.to_string());
                let s = manifest_json_ex_aux(
                    i,
                    &c_tv,
                    &new_path,
                    &new_indent,
                    sindent,
                    newline,
                    kv_sep,
                    depth - 1,
                )?;
                array_lines.push(format!("{}{}", new_indent, s));
            }
            lines.push_str(&array_lines.join(&format!(",{}", newline)));
            lines.push_str(&format!("{}{}]", newline, cindent));
            Ok(lines)
        }
        Value::Object(v) => {
            let new_indent = format!("{}{}", cindent, sindent);
            let mut lines = format!("{{{}", newline);

            let fields = object_fields_sorted(v, Hidden::Without);
            let mut object_lines = Vec::with_capacity(fields.len());
            for field_name in fields {
                let field_value = object_index(i, &SelfBinding::for_object(v), &field_name)?;

                let field_name_marshalled = json_encode_string(&field_name);

                let new_path = path_with(path, field_name);
                let mvs = manifest_json_ex_aux(
                    i,
                    &field_value,
                    &new_path,
                    &new_indent,
                    sindent,
                    newline,
                    kv_sep,
                    depth - 1,
                )?;

                object_lines.push(format!(
                    "{}{}{}{}",
                    new_indent, field_name_marshalled, kv_sep, mvs
                ));
            }
            lines.push_str(&object_lines.join(&format!(",{}", newline)));
            lines.push_str(&format!("{}{}}}", newline, cindent));
            Ok(lines)
        }
    }
}

// TOML
// -------------------------------------

/// Checks whether an object or array is a section - a TOML section is an
/// object, or an array that has all of its children being objects.
fn toml_is_section(i: &mut Interpreter, val: &Value) -> EvalResult<bool> {
    match val {
        Value::Object(_) => Ok(true),
        Value::Array(v) => {
            if v.is_empty() {
                return Ok(false);
            }

            for thunk in v.elements.iter() {
                let thunk_value = thunk.get_value(i)?;
                match thunk_value {
                    // This is expected, return true if all children are
                    // objects.
                    Value::Object(_) => {}
                    // Return false if at least one child is not an object.
                    _ => return Ok(false),
                }
            }

            Ok(true)
        }
        _ => Ok(false),
    }
}

/// Encodes a string as a quoted TOML string.
fn toml_encode_string(s: &str) -> String {
    unparse_string(s)
}

/// Encodes a key, returning the same string if it does not need quoting,
/// otherwise returning it quoted.  The empty key is returned as `''`.
fn toml_encode_key(s: &str) -> String {
    if s.is_empty() {
        return "''".to_string();
    }

    let bare_allowed = s.chars().all(|c| {
        c.is_ascii_uppercase()
            || c.is_ascii_lowercase()
            || c.is_ascii_digit()
            || c == '-'
            || c == '_'
    });

    if bare_allowed {
        return s.to_string();
    }
    toml_encode_string(s)
}

/// Renders a value as a string, with proper indenting.
#[allow(clippy::too_many_arguments)]
fn toml_render_value(
    i: &mut Interpreter,
    val: &Value,
    sindent: &str,
    indexed_path: &[String],
    inline: bool,
    cindent: &str,
    depth: usize,
) -> EvalResult<String> {
    if depth == 0 {
        return Err(i.error("max manifest depth exceeded, possible infinite recursion"));
    }
    match val {
        Value::Null => Err(i.error(format!(
            "Tried to manifest \"null\" at {}",
            format_path(indexed_path)
        ))),
        Value::Boolean(v) => Ok(if *v { "true" } else { "false" }.to_string()),
        Value::Number(v) => Ok(unparse_number(*v)),
        Value::Str(v) => Ok(toml_encode_string(&v.to_string_value())),
        Value::Func(_) => Err(i.error(format!(
            "Tried to manifest function at {}",
            format_path(indexed_path)
        ))),
        Value::Array(v) => {
            if v.is_empty() {
                return Ok("[]".to_string());
            }

            // Initialize indenting and separators based on whether this is
            // added inline or not.
            let new_indent = if inline {
                String::new()
            } else {
                format!("{}{}", cindent, sindent)
            };
            let separator = if inline { " " } else { "\n" };

            // Open the square bracket to start array values.
            let mut res = format!("[{}", separator);

            // Iterate over elements and add their values to the result.
            for (j, thunk) in v.elements.iter().enumerate() {
                let thunk_value = thunk.get_value(i)?;

                let child_indexed_path = path_with(indexed_path, j.to_string());

                if j > 0 {
                    res.push(',');
                    res.push_str(separator);
                }

                res.push_str(&new_indent);
                let value = toml_render_value(
                    i,
                    &thunk_value,
                    sindent,
                    &child_indexed_path,
                    true,
                    "",
                    depth - 1,
                )?;
                res.push_str(&value);
            }

            res.push_str(separator);
            if inline {
                res.push_str(cindent);
            }

            // Close the array and return it.
            res.push(']');

            Ok(res)
        }
        Value::Object(v) => {
            let mut res = String::new();

            let fields = object_fields_sorted(v, Hidden::Without);

            // Iterate over sorted field keys and render their values.
            for (j, field_name) in fields.iter().enumerate() {
                let field_value = object_index(i, &SelfBinding::for_object(v), field_name)?;

                let child_indexed_path = path_with(indexed_path, field_name.clone());

                let value = toml_render_value(
                    i,
                    &field_value,
                    sindent,
                    &child_indexed_path,
                    true,
                    "",
                    depth - 1,
                )?;

                if j > 0 {
                    res.push_str(", ");
                }
                res.push_str(&toml_encode_key(field_name));
                res.push_str(" = ");
                res.push_str(&value);
            }

            // Wrap fields in an array.
            Ok(format!("{{ {} }}", res))
        }
    }
}

fn toml_render_table_array(
    i: &mut Interpreter,
    v: &ArrayRef,
    sindent: &str,
    path: &[String],
    indexed_path: &[String],
    cindent: &str,
    depth: usize,
) -> EvalResult<String> {
    if depth == 0 {
        return Err(i.error("max manifest depth exceeded, possible infinite recursion"));
    }

    let mut sections = Vec::with_capacity(v.len());

    // Render all elements of an array.
    for (j, thunk) in v.elements.iter().enumerate() {
        let thunk_value = thunk.get_value(i)?;

        match &thunk_value {
            Value::Object(tv) => {
                // Render the entire path as the section name.
                let mut section = format!("{}[[", cindent);

                for (index, element) in path.iter().enumerate() {
                    if index > 0 {
                        section.push('.');
                    }
                    section.push_str(&toml_encode_key(element));
                }

                section.push_str("]]");

                // Add a newline if the table has elements.
                if !object_fields(tv, Hidden::Without).is_empty() {
                    section.push('\n');
                }

                let child_indexed_path = path_with(indexed_path, j.to_string());

                // Render the table and add it to the result.
                let table = toml_table_internal(
                    i,
                    tv,
                    sindent,
                    path,
                    &child_indexed_path,
                    &format!("{}{}", cindent, sindent),
                    depth - 1,
                )?;
                section.push_str(&table);

                sections.push(section);
            }
            _ => {
                return Err(i.error(format!(
                    "invalid type for section: {}",
                    go_type_of(&thunk_value)
                )))
            }
        }
    }

    // Combine all sections.
    Ok(sections.join("\n\n"))
}

fn toml_render_table(
    i: &mut Interpreter,
    v: &ObjectRef,
    sindent: &str,
    path: &[String],
    indexed_path: &[String],
    cindent: &str,
    depth: usize,
) -> EvalResult<String> {
    if depth == 0 {
        return Err(i.error("max manifest depth exceeded, possible infinite recursion"));
    }
    let mut res = format!("{}[", cindent);
    for (index, element) in path.iter().enumerate() {
        if index > 0 {
            res.push('.');
        }
        res.push_str(&toml_encode_key(element));
    }
    res.push(']');
    if !object_fields(v, Hidden::Without).is_empty() {
        res.push('\n');
    }

    let table = toml_table_internal(
        i,
        v,
        sindent,
        path,
        indexed_path,
        &format!("{}{}", cindent, sindent),
        depth - 1,
    )?;
    res.push_str(&table);

    Ok(res)
}

fn toml_table_internal(
    i: &mut Interpreter,
    v: &ObjectRef,
    sindent: &str,
    path: &[String],
    indexed_path: &[String],
    cindent: &str,
    depth: usize,
) -> EvalResult<String> {
    if depth == 0 {
        return Err(i.error("max manifest depth exceeded, possible infinite recursion"));
    }
    let mut res_fields: Vec<String> = Vec::new();
    let mut res_sections: Vec<String> = vec![String::new()];
    let fields = object_fields_sorted(v, Hidden::Without);

    // Iterate over non-section items.
    for field_name in fields.iter() {
        let field_value = object_index(i, &SelfBinding::for_object(v), field_name)?;

        let is_section = toml_is_section(i, &field_value)?;

        let child_indexed_path = path_with(indexed_path, field_name.clone());

        if is_section {
            // Render as a section and add to the array of sections.
            let child_path = path_with(path, field_name.clone());

            match &field_value {
                Value::Object(fv) => {
                    let section = toml_render_table(
                        i,
                        fv,
                        sindent,
                        &child_path,
                        &child_indexed_path,
                        cindent,
                        depth - 1,
                    )?;
                    res_sections.push(section);
                }
                Value::Array(fv) => {
                    let section = toml_render_table_array(
                        i,
                        fv,
                        sindent,
                        &child_path,
                        &child_indexed_path,
                        cindent,
                        depth - 1,
                    )?;
                    res_sections.push(section);
                }
                _ => {
                    return Err(i.error(format!(
                        "invalid type for section: {}",
                        go_type_of(&field_value)
                    )))
                }
            }
        } else {
            // Render as a value and append to the result fields.
            let rendered_value = toml_render_value(
                i,
                &field_value,
                sindent,
                &child_indexed_path,
                false,
                "",
                depth - 1,
            )?;
            let line = format!("{} = {}", toml_encode_key(field_name), rendered_value);
            res_fields.extend(line.split('\n').map(|part| part.to_string()));
        }
    }

    // Create the result string.
    let mut res = String::new();

    if !res_fields.is_empty() {
        res.push_str(cindent);
    }
    res.push_str(&res_fields.join(&format!("\n{}", cindent)));
    res.push_str(&res_sections.join("\n\n"));
    Ok(res)
}

pub fn builtin_manifest_toml_ex(
    i: &mut Interpreter,
    arguments: Vec<Option<Value>>,
) -> EvalResult<Value> {
    let val = arguments[0]
        .clone()
        .expect("manifestTomlEx without a value");
    let vindent = i.get_string(
        arguments[1]
            .as_ref()
            .expect("manifestTomlEx without an indent"),
    )?;
    let sindent = vindent.to_string_value();

    match &val {
        Value::Object(v) => {
            let depth = i.max_stack();
            let res = toml_table_internal(i, v, &sindent, &[], &[], "", depth)?;
            Ok(Value::str(&res))
        }
        v => Err(i.error(format!(
            "TOML body must be an object. Got {}",
            v.type_name()
        ))),
    }
}

// YAML
// -------------------------------------

const YAML_INDENT: &str = "  ";

/// Words that cannot be used as bare YAML keys.
const YAML_RESERVED: &[&str] = &[
    // Boolean types taken from https://yaml.org/type/bool.html
    "true", "false", "yes", "no", "on", "off", "y", "n",
    // Numerical words taken from https://yaml.org/type/float.html
    ".nan", "-.inf", "+.inf", ".inf", "null",
    // Invalid keys that contain no invalid characters
    "-", "---", "''",
];

fn yaml_reserved_string(s: &str) -> bool {
    YAML_RESERVED
        .iter()
        .any(|r| crate::builtins::equal_fold(s, r))
}

/// Matches `^(?:[0-9]*-){2}[0-9]*$`.
fn yaml_timestamp_pattern(s: &str) -> bool {
    let parts: Vec<&str> = s.split('-').collect();
    parts.len() == 3
        && parts
            .iter()
            .all(|part| part.bytes().all(|b| b.is_ascii_digit()))
}

/// Matches `^[-+]?0b[0-1_]+$`.
fn yaml_binary_pattern(s: &str) -> bool {
    let rest = s.strip_prefix(['-', '+']).unwrap_or(s);
    match rest.strip_prefix("0b") {
        Some(digits) => {
            !digits.is_empty() && digits.bytes().all(|b| b == b'0' || b == b'1' || b == b'_')
        }
        None => false,
    }
}

/// Matches `[-+]?0x[0-9a-fA-F_]+` anywhere in the string.
fn yaml_hex_pattern(s: &str) -> bool {
    let bytes = s.as_bytes();
    for start in 0..bytes.len() {
        let rest = &s[start..];
        let digits = rest.strip_prefix(['-', '+']).unwrap_or(rest);
        if let Some(digits) = digits.strip_prefix("0x") {
            let count = digits
                .bytes()
                .take_while(|b| b.is_ascii_hexdigit() || *b == b'_')
                .count();
            if count > 0 {
                return true;
            }
        }
    }
    false
}

fn yaml_bare_safe(s: &str) -> bool {
    if s.is_empty() {
        return false;
    }

    // The string contains an unsafe character.
    for c in s.chars() {
        let is_alpha = c.is_ascii_uppercase() || c.is_ascii_lowercase();
        let is_digit = c.is_ascii_digit();

        if !is_alpha && !is_digit && c != '_' && c != '-' && c != '/' && c != '.' {
            return false;
        }
    }

    if yaml_reserved_string(s) {
        return false;
    }

    if yaml_timestamp_pattern(s) {
        return false;
    }

    // Check binary and hexadecimal numbers.
    if yaml_binary_pattern(s) || yaml_hex_pattern(s) {
        return false;
    }

    // Is it an integer?
    if parse_go_atoi(s).is_some() {
        return false;
    }
    // Is it a float?
    if parse_go_float(s).is_some() {
        return false;
    }

    true
}

/// Parses an integer like Go's `strconv.Atoi`.
fn parse_go_atoi(s: &str) -> Option<i64> {
    let digits = s.strip_prefix(['+', '-']).unwrap_or(s);
    if digits.is_empty() || !digits.bytes().all(|b| b.is_ascii_digit()) {
        return None;
    }
    s.parse::<i64>().ok()
}

/// Parses a float like Go's `strconv.ParseFloat`.
fn parse_go_float(s: &str) -> Option<f64> {
    let lower = s.to_ascii_lowercase();
    // Go accepts "inf", "infinity" and "nan" with an optional sign, as well as
    // hexadecimal floats, which Rust's parser rejects; the other forms are the
    // same.
    let unsigned = lower.strip_prefix(['+', '-']).unwrap_or(lower.as_str());
    if matches!(unsigned, "inf" | "infinity" | "nan") {
        return Some(0.0);
    }
    if unsigned.starts_with("0x") {
        return None;
    }
    // Go allows underscores only in some forms; it is simpler to reject them.
    if lower.contains('_') {
        return None;
    }
    lower.parse::<f64>().ok()
}

pub fn builtin_manifest_yaml_doc(
    i: &mut Interpreter,
    arguments: Vec<Option<Value>>,
) -> EvalResult<Value> {
    let val = arguments[0]
        .clone()
        .expect("manifestYamlDoc without a value");
    let vindent_arr_in_obj = i.get_boolean(
        arguments[1]
            .as_ref()
            .expect("manifestYamlDoc without indent_array_in_object"),
    )?;
    let vquote_keys = i.get_boolean(
        arguments[2]
            .as_ref()
            .expect("manifestYamlDoc without quote_keys"),
    )?;

    let mut buf = String::new();
    let depth = i.max_stack();
    manifest_yaml_doc_aux(
        i,
        &val,
        &mut buf,
        "",
        vindent_arr_in_obj,
        vquote_keys,
        depth,
    )?;

    Ok(Value::str(&buf))
}

fn manifest_yaml_doc_aux(
    i: &mut Interpreter,
    ov: &Value,
    buf: &mut String,
    cindent: &str,
    indent_arr_in_obj: bool,
    quote_keys: bool,
    depth: usize,
) -> EvalResult<()> {
    if depth == 0 {
        return Err(i.error("max manifest depth exceeded, possible infinite recursion"));
    }
    match ov {
        Value::Null => buf.push_str("null"),
        Value::Boolean(v) => buf.push_str(if *v { "true" } else { "false" }),
        Value::Str(v) => {
            let s = v.to_string_value();
            if s.is_empty() {
                buf.push_str("\"\"");
            } else if s.ends_with('\n') {
                let s = s.strip_suffix('\n').expect("string ends with a newline");
                buf.push('|');
                for line in s.split('\n') {
                    buf.push('\n');
                    buf.push_str(cindent);
                    buf.push_str(YAML_INDENT);
                    buf.push_str(line);
                }
            } else {
                buf.push_str(&unparse_string(&s));
            }
        }
        Value::Number(v) => buf.push_str(&gofmt::format_float_no_exponent(*v)),
        Value::Array(v) => {
            if v.is_empty() {
                buf.push_str("[]");
                return Ok(());
            }
            let mut cindent = cindent.to_string();
            for (ix, elem) in v.elements.iter().enumerate() {
                if ix != 0 {
                    buf.push('\n');
                    buf.push_str(&cindent);
                }
                let thunk_value = elem.get_value(i)?;
                buf.push('-');

                match &thunk_value {
                    Value::Array(v) if !v.is_empty() => {
                        buf.push('\n');
                        buf.push_str(&cindent);
                        buf.push_str(YAML_INDENT);
                    }
                    _ => buf.push(' '),
                }

                let prev_indent = cindent.clone();
                match &thunk_value {
                    Value::Array(_) | Value::Object(_) => {
                        cindent = format!("{}{}", cindent, YAML_INDENT)
                    }
                    _ => {}
                }

                manifest_yaml_doc_aux(
                    i,
                    &thunk_value,
                    buf,
                    &cindent,
                    indent_arr_in_obj,
                    quote_keys,
                    depth - 1,
                )?;
                cindent = prev_indent;
            }
        }
        Value::Object(v) => {
            let fields = object_fields_sorted(v, Hidden::Without);
            if fields.is_empty() {
                buf.push_str("{}");
                return Ok(());
            }
            let mut cindent = cindent.to_string();
            for (ix, field_name) in fields.iter().enumerate() {
                let field_value = object_index(i, &SelfBinding::for_object(v), field_name)?;

                if ix != 0 {
                    buf.push('\n');
                    buf.push_str(&cindent);
                }

                let key_str = if quote_keys || !yaml_bare_safe(field_name) {
                    escape_string_json(field_name)
                } else {
                    field_name.clone()
                };
                buf.push_str(&key_str);
                buf.push(':');

                let prev_indent = cindent.clone();
                match &field_value {
                    Value::Array(v) if !v.is_empty() => {
                        buf.push('\n');
                        buf.push_str(&cindent);
                        if indent_arr_in_obj {
                            buf.push_str(YAML_INDENT);
                            cindent = format!("{}{}", cindent, YAML_INDENT);
                        }
                    }
                    Value::Object(v) => {
                        if !object_fields(v, Hidden::Without).is_empty() {
                            buf.push('\n');
                            buf.push_str(&cindent);
                            buf.push_str(YAML_INDENT);
                            cindent = format!("{}{}", cindent, YAML_INDENT);
                        } else {
                            buf.push(' ');
                        }
                    }
                    _ => buf.push(' '),
                }
                manifest_yaml_doc_aux(
                    i,
                    &field_value,
                    buf,
                    &cindent,
                    indent_arr_in_obj,
                    quote_keys,
                    depth - 1,
                )?;
                cindent = prev_indent;
            }
        }
        // Functions are not handled by the original implementation either.
        Value::Func(_) => {}
    }
    Ok(())
}
