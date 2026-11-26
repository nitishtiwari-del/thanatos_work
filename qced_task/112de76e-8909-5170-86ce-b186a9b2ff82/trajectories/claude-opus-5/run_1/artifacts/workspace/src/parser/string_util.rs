/*
Copyright 2016 Google Inc. All rights reserved.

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

use crate::ast::LocationRange;
use crate::errors::StaticError;

fn decode_hex4(s: &str) -> Option<u32> {
    let bytes = s.as_bytes();
    if bytes.len() < 4 || !bytes[..4].iter().all(u8::is_ascii_hexdigit) {
        return None;
    }
    u32::from_str_radix(&s[..4], 16).ok()
}

fn first_four_bytes(s: &str) -> String {
    let end = std::cmp::min(4, s.len());
    String::from_utf8_lossy(&s.as_bytes()[..end]).into_owned()
}

/// Compiles out the escape codes in a string.
pub fn string_unescape(loc: &LocationRange, s: &str) -> Result<String, StaticError> {
    let mut buf = String::new();
    let bytes = s.as_bytes();
    let mut i = 0;
    // Read one rune at a time.
    while i < s.len() {
        let c = s[i..].chars().next().unwrap();
        i += c.len_utf8();
        if c != '\\' {
            buf.push(c);
            continue;
        }
        if i >= s.len() {
            return Err(StaticError::new(
                "Truncated escape sequence in string literal.",
                loc.clone(),
            ));
        }
        let c2 = s[i..].chars().next().unwrap();
        i += c2.len_utf8();
        match c2 {
            '"' => buf.push('"'),
            '\'' => buf.push('\''),
            '\\' => buf.push('\\'),
            // See json.org, \/ is a valid escape.
            '/' => buf.push('/'),
            'b' => buf.push('\u{8}'),
            'f' => buf.push('\u{c}'),
            'n' => buf.push('\n'),
            'r' => buf.push('\r'),
            't' => buf.push('\t'),
            'u' => {
                if i + 4 > s.len() {
                    return Err(StaticError::new(
                        "Truncated unicode escape sequence in string literal.",
                        loc.clone(),
                    ));
                }
                let mut code = match decode_hex4(&s[i..]) {
                    Some(code) => code,
                    None => {
                        return Err(StaticError::new(
                            format!(
                                "Unicode escape sequence was malformed: {}",
                                first_four_bytes(s)
                            ),
                            loc.clone(),
                        ))
                    }
                };
                i += 4;
                if (0xd800..0xe000).contains(&code) {
                    let high_surrogate = code;
                    if i + 6 > s.len() {
                        return Err(StaticError::new(
                            "Truncated unicode surrogate pair escape sequence in string literal.",
                            loc.clone(),
                        ));
                    }
                    if &bytes[i..i + 2] != b"\\u" {
                        return Err(StaticError::new(
                            "Unicode surrogate pair escape sequence missing low surrogate in string literal.",
                            loc.clone(),
                        ));
                    }
                    i += 2;
                    let low_surrogate = match decode_hex4(&s[i..]) {
                        Some(code) => code,
                        None => {
                            return Err(StaticError::new(
                                format!(
                                    "Unicode low surrogate escape sequence was malformed: {}",
                                    first_four_bytes(s)
                                ),
                                loc.clone(),
                            ))
                        }
                    };
                    i += 4;
                    code = decode_surrogate_pair(high_surrogate, low_surrogate);
                }
                buf.push(char::from_u32(code).unwrap_or('\u{fffd}'));
            }
            _ => {
                return Err(StaticError::new(
                    format!("Unknown escape sequence in string literal: \\{}", c2),
                    loc.clone(),
                ))
            }
        }
    }
    Ok(buf)
}

/// Decodes a UTF-16 surrogate pair the same way as Go's `utf16.DecodeRune`,
/// which yields the replacement character for invalid pairs.
fn decode_surrogate_pair(high: u32, low: u32) -> u32 {
    if (0xd800..0xdc00).contains(&high) && (0xdc00..0xe000).contains(&low) {
        (high - 0xd800) * 0x400 + (low - 0xdc00) + 0x10000
    } else {
        0xfffd
    }
}

/// Does the opposite of `string_unescape`.
pub fn string_escape(s: &str, single: bool) -> String {
    let mut buf = String::new();
    for c in s.chars() {
        match c {
            '"' => {
                if !single {
                    buf.push('\\');
                }
                buf.push(c);
            }
            '\'' => {
                if single {
                    buf.push('\\');
                }
                buf.push(c);
            }
            '\\' => {
                buf.push('\\');
                buf.push(c);
            }
            '\u{8}' => buf.push_str("\\b"),
            '\u{c}' => buf.push_str("\\f"),
            '\n' => buf.push_str("\\n"),
            '\r' => buf.push_str("\\r"),
            '\t' => buf.push_str("\\t"),
            '\0' => buf.push_str("\\u0000"),
            _ => {
                let v = c as u32;
                if v < 0x20 || (0x7f..=0x9f).contains(&v) {
                    buf.push_str(&format!("\\u{:04x}", v));
                } else {
                    buf.push(c);
                }
            }
        }
    }
    buf
}
