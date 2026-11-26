/*
Copyright 2019 Google Inc. All rights reserved.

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

//! Decoding of YAML documents into the JSON data model, as used by
//! `std.parseYaml`.
//!
//! YAML documents are separated the same way as the original implementation
//! does, which converts each document to JSON separately.

use std::collections::BTreeMap;

use yaml_rust2::parser::{Event, EventReceiver, Parser, Tag};
use yaml_rust2::scanner::TScalarStyle;

use crate::gofmt;
use crate::interpreter::Json;

const DOC_START_MARKER: &str = "---";

/// Parses a YAML stream, returning one JSON value per document and whether the
/// input was an explicit stream of documents.
pub fn parse_documents(input: &str) -> Result<(Vec<Json>, bool), String> {
    let (chunks, is_stream) = split_documents(input);
    let mut docs = Vec::new();
    for chunk in chunks {
        if chunk.is_empty() {
            // An empty document is interpreted as null.
            docs.push(Json::Null);
            continue;
        }
        docs.push(parse_document(&chunk)?);
    }
    Ok((docs, is_stream))
}

/// Splits a YAML stream into documents.
///
/// Per <https://yaml.org/spec/1.2.2/#912-document-markers> document content
/// lines are forbidden to contain marker sequences.  The marker sequences are
/// `---` or `...` at the start of the line, followed by space, tab, CR, LF, or
/// EOF.
fn split_documents(input: &str) -> (Vec<String>, bool) {
    let mut documents = Vec::new();
    let mut buffer = String::new();
    let mut stream = false;

    for line in read_lines(input) {
        if let Some(rest) = line.strip_prefix(DOC_START_MARKER) {
            let next = rest.chars().next();
            if next.is_none() || next == Some('\n') || next == Some(' ') || next == Some('\t') {
                stream = true;
                if !buffer.is_empty() {
                    documents.push(std::mem::take(&mut buffer));
                    // The document start marker should be included in the next
                    // document.
                    buffer.push_str(&line);
                    continue;
                }
            }
        }
        buffer.push_str(&line);
    }
    if !buffer.is_empty() {
        documents.push(buffer);
    }

    (documents, stream)
}

/// Splits the input into lines that always end with a newline, like the
/// original implementation's line reader does.
fn read_lines(input: &str) -> Vec<String> {
    let mut lines = Vec::new();
    let parts: Vec<&str> = input.split('\n').collect();
    for (index, part) in parts.iter().enumerate() {
        let last = index + 1 == parts.len();
        if last && part.is_empty() {
            // The input ended with a newline, so there is no final line.
            break;
        }
        // A line that was terminated by a newline has its carriage return
        // stripped as well.
        let content = if last {
            *part
        } else {
            part.strip_suffix('\r').unwrap_or(part)
        };
        lines.push(format!("{}\n", content));
    }
    lines
}

/// Parses a single YAML document into a JSON value.
fn parse_document(input: &str) -> Result<Json, String> {
    let mut builder = Builder::default();
    let mut parser = Parser::new_from_str(input);
    parser
        .load(&mut builder, true)
        .map_err(|err| err.to_string())?;
    if let Some(err) = builder.error {
        return Err(err);
    }
    // Only the first document of a chunk is decoded, like Go's yaml.Unmarshal.
    Ok(builder.documents.into_iter().next().unwrap_or(Json::Null))
}

enum Frame {
    Array {
        elements: Vec<Json>,
        anchor: usize,
    },
    Object {
        fields: BTreeMap<String, Json>,
        key: Option<Json>,
        anchor: usize,
    },
}

#[derive(Default)]
struct Builder {
    stack: Vec<Frame>,
    documents: Vec<Json>,
    anchors: BTreeMap<usize, Json>,
    error: Option<String>,
}

impl Builder {
    fn insert(&mut self, value: Json) {
        match self.stack.last_mut() {
            None => self.documents.push(value),
            Some(Frame::Array { elements, .. }) => elements.push(value),
            Some(Frame::Object { fields, key, .. }) => match key.take() {
                None => *key = Some(value),
                Some(k) => match json_map_key(&k) {
                    Ok(name) => {
                        fields.insert(name, value);
                    }
                    Err(err) => self.error = Some(err),
                },
            },
        }
    }

    fn remember(&mut self, anchor: usize, value: &Json) {
        if anchor > 0 {
            self.anchors.insert(anchor, value.clone());
        }
    }
}

impl EventReceiver for Builder {
    fn on_event(&mut self, ev: Event) {
        match ev {
            Event::Scalar(value, style, anchor, tag) => {
                let value = resolve_scalar(&value, style, tag.as_ref());
                self.remember(anchor, &value);
                self.insert(value);
            }
            Event::SequenceStart(anchor, _) => self.stack.push(Frame::Array {
                elements: Vec::new(),
                anchor,
            }),
            Event::SequenceEnd => {
                if let Some(Frame::Array { elements, anchor }) = self.stack.pop() {
                    let value = Json::Array(elements);
                    self.remember(anchor, &value);
                    self.insert(value);
                }
            }
            Event::MappingStart(anchor, _) => self.stack.push(Frame::Object {
                fields: BTreeMap::new(),
                key: None,
                anchor,
            }),
            Event::MappingEnd => {
                if let Some(Frame::Object { fields, anchor, .. }) = self.stack.pop() {
                    let value = Json::Object(fields);
                    self.remember(anchor, &value);
                    self.insert(value);
                }
            }
            Event::Alias(id) => {
                let value = self.anchors.get(&id).cloned().unwrap_or(Json::Null);
                self.insert(value);
            }
            Event::Nothing
            | Event::StreamStart
            | Event::StreamEnd
            | Event::DocumentStart
            | Event::DocumentEnd => {}
        }
    }
}

/// The string representation of a mapping key, like the one the original
/// implementation gets when converting YAML to JSON.
fn json_map_key(key: &Json) -> Result<String, String> {
    match key {
        Json::String(s) => Ok(s.clone()),
        Json::Number(n) => Ok(gofmt::format_float(*n)),
        Json::Bool(b) => Ok(if *b { "true" } else { "false" }.to_string()),
        _ => Err("Unsupported map key".to_string()),
    }
}

/// Resolves a YAML scalar to a JSON value the way go-yaml does.
fn resolve_scalar(value: &str, style: TScalarStyle, tag: Option<&Tag>) -> Json {
    if let Some(tag) = tag {
        if tag.handle == "tag:yaml.org,2002:" {
            return match tag.suffix.as_str() {
                "str" => Json::String(value.to_string()),
                "bool" => match resolve_bool(value) {
                    Some(b) => Json::Bool(b),
                    None => Json::String(value.to_string()),
                },
                "int" => match resolve_int(value) {
                    Some(n) => Json::Number(n),
                    None => Json::String(value.to_string()),
                },
                "float" => match resolve_float(value) {
                    Some(n) => Json::Number(n),
                    None => Json::String(value.to_string()),
                },
                "null" => Json::Null,
                _ => Json::String(value.to_string()),
            };
        }
        return Json::String(value.to_string());
    }
    if style != TScalarStyle::Plain {
        return Json::String(value.to_string());
    }
    resolve_plain_scalar(value)
}

fn resolve_plain_scalar(value: &str) -> Json {
    if value.is_empty() || matches!(value, "~" | "null" | "Null" | "NULL") {
        return Json::Null;
    }
    if let Some(b) = resolve_bool(value) {
        return Json::Bool(b);
    }
    if let Some(timestamp) = resolve_timestamp(value) {
        return Json::String(timestamp);
    }
    if let Some(n) = resolve_int(value) {
        return Json::Number(n);
    }
    if let Some(n) = resolve_float(value) {
        return Json::Number(n);
    }
    Json::String(value.to_string())
}

/// Resolves a YAML timestamp, which go-yaml turns into a date that is then
/// converted to JSON as an RFC 3339 string.
///
/// The accepted forms are the ones go-yaml accepts: a date, a date and a time
/// without a time zone, and RFC 3339, all of them with optionally short date
/// and time fields.
fn resolve_timestamp(s: &str) -> Option<String> {
    // Quick check: all date formats start with four digits and a dash.
    let bytes = s.as_bytes();
    if bytes.len() < 5 || !bytes[..4].iter().all(u8::is_ascii_digit) || bytes[4] != b'-' {
        return None;
    }

    let (date, rest) = match s.find(['T', 't', ' ']) {
        Some(index) => (&s[..index], Some((&s[index..index + 1], &s[index + 1..]))),
        None => (s, None),
    };

    let mut fields = date.split('-');
    let year: u32 = parse_number(fields.next()?)?;
    let month: u32 = parse_number(fields.next()?)?;
    let day: u32 = parse_number(fields.next()?)?;
    if fields.next().is_some()
        || !(1..=12).contains(&month)
        || day < 1
        || day > days_in_month(year, month)
    {
        return None;
    }

    let (separator, time) = match rest {
        None => {
            return Some(format!("{:04}-{:02}-{:02}T00:00:00Z", year, month, day));
        }
        Some(rest) => rest,
    };

    // A space separator is only allowed without a time zone, and the `T`
    // separators are only allowed with one.
    let (time, zone) = match time.find(['Z', 'z', '+']) {
        Some(index) => (&time[..index], &time[index..]),
        None => match time[1..].find('-') {
            Some(index) => (&time[..index + 1], &time[index + 1..]),
            None => (time, ""),
        },
    };
    if (separator == " ") != zone.is_empty() {
        return None;
    }

    let (seconds, fraction) = match time.split_once('.') {
        Some((seconds, fraction)) => (seconds, fraction),
        None => (time, ""),
    };
    let mut fields = seconds.split(':');
    let hour: u32 = parse_number(fields.next()?)?;
    let minute: u32 = parse_number(fields.next()?)?;
    let second: u32 = parse_number(fields.next()?)?;
    if fields.next().is_some() || hour > 23 || minute > 59 || second > 59 {
        return None;
    }
    if !fraction.is_empty() && !fraction.bytes().all(|b| b.is_ascii_digit()) {
        return None;
    }
    // Nanosecond precision, with the trailing zeros removed.
    let fraction = fraction.trim_end_matches('0');
    let fraction = if fraction.is_empty() {
        String::new()
    } else {
        format!(".{}", &fraction[..std::cmp::min(9, fraction.len())])
    };

    let zone = match zone {
        "" | "Z" | "z" => "Z".to_string(),
        zone => {
            let (sign, offset) = zone.split_at(1);
            let (hours, minutes) = offset.split_once(':')?;
            // The offset fields are not allowed to be short.
            if hours.len() != 2 || minutes.len() != 2 {
                return None;
            }
            let hours: u32 = parse_number(hours)?;
            let minutes: u32 = parse_number(minutes)?;
            if hours > 23 || minutes > 59 {
                return None;
            }
            format!("{}{:02}:{:02}", sign, hours, minutes)
        }
    };

    Some(format!(
        "{:04}-{:02}-{:02}T{:02}:{:02}:{:02}{}{}",
        year, month, day, hour, minute, second, fraction, zone
    ))
}

fn parse_number(s: &str) -> Option<u32> {
    if s.is_empty() || !s.bytes().all(|b| b.is_ascii_digit()) {
        return None;
    }
    s.parse().ok()
}

fn days_in_month(year: u32, month: u32) -> u32 {
    match month {
        1 | 3 | 5 | 7 | 8 | 10 | 12 => 31,
        4 | 6 | 9 | 11 => 30,
        _ => {
            if year.is_multiple_of(4) && (!year.is_multiple_of(100) || year.is_multiple_of(400)) {
                29
            } else {
                28
            }
        }
    }
}

/// The boolean words recognised by YAML 1.1, as implemented by go-yaml.
fn resolve_bool(value: &str) -> Option<bool> {
    match value {
        "y" | "Y" | "yes" | "Yes" | "YES" | "true" | "True" | "TRUE" | "on" | "On" | "ON" => {
            Some(true)
        }
        "n" | "N" | "no" | "No" | "NO" | "false" | "False" | "FALSE" | "off" | "Off" | "OFF" => {
            Some(false)
        }
        _ => None,
    }
}

fn resolve_int(value: &str) -> Option<f64> {
    let (negative, digits) = match value.strip_prefix('-') {
        Some(rest) => (true, rest),
        None => (false, value.strip_prefix('+').unwrap_or(value)),
    };
    if digits.is_empty() {
        return None;
    }
    let parsed = if let Some(hex) = digits.strip_prefix("0x") {
        parse_radix(hex, 16)
    } else if let Some(octal) = digits.strip_prefix("0o") {
        parse_radix(octal, 8)
    } else if let Some(binary) = digits.strip_prefix("0b") {
        parse_radix(binary, 2)
    } else if digits.len() > 1 && digits.starts_with('0') {
        parse_radix(&digits[1..], 8)
    } else {
        parse_radix(digits, 10)
    }?;
    Some(if negative { -parsed } else { parsed })
}

fn parse_radix(digits: &str, radix: u32) -> Option<f64> {
    let digits: String = digits.chars().filter(|c| *c != '_').collect();
    if digits.is_empty() {
        return None;
    }
    let mut result: f64 = 0.0;
    for c in digits.chars() {
        let digit = c.to_digit(radix)?;
        result = result * f64::from(radix) + f64::from(digit);
    }
    Some(result)
}

fn resolve_float(value: &str) -> Option<f64> {
    let unsigned = value.strip_prefix(['+', '-']).unwrap_or(value);
    let negative = value.starts_with('-');
    let magnitude = match unsigned {
        ".inf" | ".Inf" | ".INF" => f64::INFINITY,
        ".nan" | ".NaN" | ".NAN" => f64::NAN,
        _ => {
            let cleaned: String = unsigned.chars().filter(|c| *c != '_').collect();
            // Reject the forms Rust accepts but YAML does not.
            if cleaned.is_empty()
                || cleaned.contains("inf")
                || cleaned.contains("nan")
                || cleaned.contains("0x")
            {
                return None;
            }
            cleaned.parse::<f64>().ok()?
        }
    };
    Some(if negative { -magnitude } else { magnitude })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn splits_documents_like_the_original() {
        let (docs, stream) = split_documents("a: 1\n---\na: 2\n");
        assert_eq!(docs, vec!["a: 1\n", "---\na: 2\n"]);
        assert!(stream);

        let (docs, stream) = split_documents("a: 1\n---a: 2\na---: 3\n");
        assert_eq!(docs, vec!["a: 1\n---a: 2\na---: 3\n"]);
        assert!(!stream);

        let (docs, stream) = split_documents("a: 1");
        assert_eq!(docs, vec!["a: 1\n"]);
        assert!(!stream);

        let (docs, stream) = split_documents("---");
        assert_eq!(docs, vec!["---\n"]);
        assert!(stream);
    }

    #[test]
    fn resolves_timestamps_like_go_yaml() {
        for (value, want) in [
            ("2001-12-14", Some("2001-12-14T00:00:00Z")),
            ("2001-1-2", Some("2001-01-02T00:00:00Z")),
            ("2001-12-14 21:59:43.10", Some("2001-12-14T21:59:43.1Z")),
            (
                "2001-12-14t21:59:43.10-05:00",
                Some("2001-12-14T21:59:43.1-05:00"),
            ),
            ("2001-12-14T21:59:43Z", Some("2001-12-14T21:59:43Z")),
            // A time zone is only allowed with a `T` separator.
            ("2001-12-14 21:59:43Z", None),
            ("2001-12-14T21:59:43", None),
            // Invalid dates and other values are not timestamps.
            ("2001-13-14", None),
            ("2001-02-30", None),
            ("2001", None),
            ("not-a-date", None),
        ] {
            assert_eq!(
                resolve_timestamp(value).as_deref(),
                want,
                "resolving {:?}",
                value
            );
        }
    }

    #[test]
    fn resolves_scalars_like_go_yaml() {
        assert!(matches!(resolve_plain_scalar(""), Json::Null));
        assert!(matches!(resolve_plain_scalar("~"), Json::Null));
        assert!(matches!(resolve_plain_scalar("yes"), Json::Bool(true)));
        assert!(matches!(resolve_plain_scalar("off"), Json::Bool(false)));
        assert!(matches!(resolve_plain_scalar("0x1f"), Json::Number(n) if n == 31.0));
        assert!(matches!(resolve_plain_scalar("010"), Json::Number(n) if n == 8.0));
        assert!(matches!(resolve_plain_scalar("1.5"), Json::Number(n) if n == 1.5));
        assert!(matches!(resolve_plain_scalar("foo"), Json::String(_)));
    }
}
