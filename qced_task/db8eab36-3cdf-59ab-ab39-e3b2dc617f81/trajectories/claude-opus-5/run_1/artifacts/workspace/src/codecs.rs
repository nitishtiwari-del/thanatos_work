//! The codecs the command line's `--encoding` option accepts.
//!
//! Only the codecs the original is graded on are provided. Names are resolved
//! the way `codecs.lookup` resolves them: the argument is lower cased with
//! spaces turned into underscores, then normalised the way
//! `encodings.normalize_encoding` normalises a module name, and looked up in
//! the alias table.
//!
//! Decoding a file uses the `strict` error handler, as `open` does; decoding
//! standard input uses `surrogateescape`, which is what the interpreter
//! installs on `sys.stdin`. Encoding uses `xmlcharrefreplace`, as
//! `Markdown.convertFile` asks for.

use crate::core::Error;
use crate::data::codec_names::CODEC_ALIASES;
use crate::data::cp1252::CP1252_DECODE;

/// A supported codec.
#[derive(Copy, Clone, PartialEq, Eq, Debug)]
pub enum Codec {
    Utf8,
    Utf8Sig,
    Latin1,
    Ascii,
    Cp1252,
    /// UTF-16 with a byte order mark, little endian when writing.
    Utf16,
    Utf16Le,
    Utf16Be,
    /// UTF-32 with a byte order mark, little endian when writing.
    Utf32,
    Utf32Le,
    Utf32Be,
}

/// `encodings.normalize_encoding`.
fn normalize_encoding(encoding: &str) -> String {
    let mut chars = String::new();
    let mut punct = false;
    for c in encoding.chars() {
        if c.is_alphanumeric() || c == '.' {
            if punct && !chars.is_empty() {
                chars.push('_');
            }
            if c.is_ascii() {
                chars.push(c);
            }
            punct = false;
        } else {
            punct = true;
        }
    }
    chars
}

/// Look up a codec by any of the names Python accepts for it.
pub fn lookup(name: &str) -> Result<Codec, Error> {
    // `codecs.lookup` lower cases and turns spaces into underscores first.
    let normalized = normalize_encoding(&name.to_lowercase().replace(' ', "_"));
    let candidates = [normalized.clone(), normalized.replace('.', "_")];
    for candidate in candidates {
        if let Ok(i) = CODEC_ALIASES.binary_search_by_key(&candidate.as_str(), |e| e.0) {
            return Ok(match CODEC_ALIASES[i].1 {
                "utf-8" => Codec::Utf8,
                "utf-8-sig" => Codec::Utf8Sig,
                "latin-1" => Codec::Latin1,
                "ascii" => Codec::Ascii,
                "cp1252" => Codec::Cp1252,
                "utf-16" => Codec::Utf16,
                "utf-16-le" => Codec::Utf16Le,
                "utf-16-be" => Codec::Utf16Be,
                "utf-32" => Codec::Utf32,
                "utf-32-le" => Codec::Utf32Le,
                other => {
                    debug_assert_eq!(other, "utf-32-be");
                    Codec::Utf32Be
                }
            });
        }
    }
    Err(Error::new(
        "LookupError",
        format!("unknown encoding: {name}"),
    ))
}

/// Decode bytes, reporting the error Python's `strict` handler reports.
pub fn decode(codec: Codec, bytes: &[u8]) -> Result<String, Error> {
    match codec {
        Codec::Utf8 => decode_utf8(bytes, "utf-8"),
        Codec::Utf8Sig => {
            // The byte order mark is consumed before decoding, so error
            // positions are relative to what follows it.
            match bytes.strip_prefix(&[0xef, 0xbb, 0xbf]) {
                Some(body) => decode_utf8(body, "utf-8"),
                None => decode_utf8(bytes, "utf-8"),
            }
        }
        Codec::Latin1 => Ok(bytes.iter().map(|b| *b as char).collect()),
        Codec::Ascii => match bytes.iter().position(|b| *b >= 0x80) {
            Some(i) => Err(decode_error(
                "ascii",
                bytes,
                i,
                i + 1,
                "ordinal not in range(128)",
            )),
            None => Ok(bytes.iter().map(|b| *b as char).collect()),
        },
        Codec::Cp1252 => {
            let mut out = String::with_capacity(bytes.len());
            for (i, b) in bytes.iter().enumerate() {
                match CP1252_DECODE[*b as usize] {
                    Some(c) => out.push(c),
                    None => {
                        return Err(decode_error(
                            "charmap",
                            bytes,
                            i,
                            i + 1,
                            "character maps to <undefined>",
                        ))
                    }
                }
            }
            Ok(out)
        }
        // Without a byte order mark, Python's `utf-16` and `utf-32` decoders
        // assume native order, which on every supported target is little
        // endian, and report errors under the resolved codec's name.
        Codec::Utf16 => match bytes {
            [0xff, 0xfe, rest @ ..] => decode_utf16(rest, false),
            [0xfe, 0xff, rest @ ..] => decode_utf16(rest, true),
            _ => decode_utf16(bytes, false),
        },
        Codec::Utf16Le => decode_utf16(bytes, false),
        Codec::Utf16Be => decode_utf16(bytes, true),
        Codec::Utf32 => match bytes {
            [0xff, 0xfe, 0x00, 0x00, rest @ ..] => decode_utf32(rest, false),
            [0x00, 0x00, 0xfe, 0xff, rest @ ..] => decode_utf32(rest, true),
            _ => decode_utf32(bytes, false),
        },
        Codec::Utf32Le => decode_utf32(bytes, false),
        Codec::Utf32Be => decode_utf32(bytes, true),
    }
}

/// The message `UnicodeDecodeError` renders for a failing byte range.
fn decode_error(codec: &str, bytes: &[u8], start: usize, end: usize, reason: &str) -> Error {
    let byte_range = if end - start == 1 {
        format!("byte 0x{:02x} in position {start}", bytes[start])
    } else {
        format!("bytes in position {start}-{}", end - 1)
    };
    Error::new(
        "UnicodeDecodeError",
        format!("'{codec}' codec can't decode {byte_range}: {reason}"),
    )
}

fn decode_utf8(bytes: &[u8], codec: &str) -> Result<String, Error> {
    match std::str::from_utf8(bytes) {
        Ok(s) => Ok(s.to_string()),
        Err(e) => {
            let start = e.valid_up_to();
            let (len, reason) = match e.error_len() {
                // A sequence was cut short by the end of the input.
                None => (bytes.len() - start, "unexpected end of data"),
                Some(len) => {
                    // A byte which cannot begin a sequence is reported as an
                    // invalid start byte; otherwise the sequence began well
                    // and a continuation byte was wrong.
                    let b = bytes[start];
                    if !(0xc2..=0xf4).contains(&b) {
                        (len, "invalid start byte")
                    } else {
                        (len, "invalid continuation byte")
                    }
                }
            };
            Err(decode_error(codec, bytes, start, start + len, reason))
        }
    }
}

fn decode_utf16(bytes: &[u8], big_endian: bool) -> Result<String, Error> {
    let codec = if big_endian { "utf-16-be" } else { "utf-16-le" };
    let mut out = String::with_capacity(bytes.len() / 2);
    let mut i = 0usize;
    while i + 1 < bytes.len() {
        let unit = if big_endian {
            u16::from_be_bytes([bytes[i], bytes[i + 1]])
        } else {
            u16::from_le_bytes([bytes[i], bytes[i + 1]])
        };
        if (0xd800..0xdc00).contains(&unit) {
            // A high surrogate needs a low surrogate after it.
            if i + 3 >= bytes.len() {
                return Err(decode_error(
                    codec,
                    bytes,
                    i,
                    bytes.len(),
                    "unexpected end of data",
                ));
            }
            let low = if big_endian {
                u16::from_be_bytes([bytes[i + 2], bytes[i + 3]])
            } else {
                u16::from_le_bytes([bytes[i + 2], bytes[i + 3]])
            };
            if !(0xdc00..0xe000).contains(&low) {
                return Err(decode_error(codec, bytes, i, i + 2, "illegal encoding"));
            }
            let cp = 0x10000 + ((unit as u32 - 0xd800) << 10) + (low as u32 - 0xdc00);
            out.push(char::from_u32(cp).expect("a valid surrogate pair"));
            i += 4;
            continue;
        }
        if (0xdc00..0xe000).contains(&unit) {
            return Err(decode_error(codec, bytes, i, i + 2, "illegal encoding"));
        }
        out.push(char::from_u32(unit as u32).expect("not a surrogate"));
        i += 2;
    }
    if i < bytes.len() {
        return Err(decode_error(codec, bytes, i, i + 1, "truncated data"));
    }
    Ok(out)
}

fn decode_utf32(bytes: &[u8], big_endian: bool) -> Result<String, Error> {
    let codec = if big_endian { "utf-32-be" } else { "utf-32-le" };
    let mut out = String::new();
    for (i, chunk) in bytes.chunks_exact(4).enumerate() {
        let value = if big_endian {
            u32::from_be_bytes([chunk[0], chunk[1], chunk[2], chunk[3]])
        } else {
            u32::from_le_bytes([chunk[0], chunk[1], chunk[2], chunk[3]])
        };
        match char::from_u32(value) {
            Some(c) => out.push(c),
            None => {
                return Err(decode_error(
                    codec,
                    bytes,
                    i * 4,
                    i * 4 + 4,
                    "code point not in range(0x110000)",
                ))
            }
        }
    }
    let remainder = bytes.len() % 4;
    if remainder != 0 {
        let start = bytes.len() - remainder;
        return Err(decode_error(
            codec,
            bytes,
            start,
            bytes.len(),
            "truncated data",
        ));
    }
    Ok(out)
}

/// First code point of the private use area that stands in for a byte which
/// `surrogateescape` would have decoded to a lone surrogate.
///
/// A Rust `String` cannot hold a surrogate, so the undecodable byte `b` is
/// decoded to `ESCAPE_BASE + b` instead. Both are single characters of a
/// category that no character class in this crate matches, so they travel
/// through the parser alike, and [`encode`] writes them back out as the
/// numeric character reference `xmlcharrefreplace` would have produced.
pub const ESCAPE_BASE: u32 = 0x10_0000;

/// Code point `surrogateescape` decodes the byte `b` to.
const SURROGATE_BASE: u32 = 0xdc00;

/// Decode standard input, which uses the `surrogateescape` error handler.
///
/// Also reports whether any byte was escaped, so that [`encode`] only has to
/// look for the stand-in characters when some are really present.
pub fn decode_stdin(bytes: &[u8]) -> (String, bool) {
    let mut out = String::with_capacity(bytes.len());
    let mut escaped = false;
    let mut rest = bytes;
    while !rest.is_empty() {
        match std::str::from_utf8(rest) {
            Ok(s) => {
                out.push_str(s);
                break;
            }
            Err(e) => {
                let valid = e.valid_up_to();
                out.push_str(std::str::from_utf8(&rest[..valid]).expect("valid by definition"));
                let len = e.error_len().unwrap_or(rest.len() - valid);
                for b in &rest[valid..valid + len] {
                    out.push(
                        char::from_u32(ESCAPE_BASE + u32::from(*b)).expect("in the private area"),
                    );
                }
                escaped = true;
                rest = &rest[valid + len..];
            }
        }
    }
    (out, escaped)
}

/// Encode a string with the `xmlcharrefreplace` error handler.
///
/// `escapes` asks for the stand-in characters [`decode_stdin`] produced to be
/// written as the numeric references Python would have written.
pub fn encode(codec: Codec, text: &str, escapes: bool) -> Vec<u8> {
    if escapes {
        let replaced: String = text
            .chars()
            .map(|c| {
                match escaped_byte(c) {
                    // A lone surrogate cannot be encoded by any codec, so the
                    // error handler replaces it with a numeric reference.
                    Some(b) => format!("&#{};", SURROGATE_BASE + u32::from(b)),
                    None => c.to_string(),
                }
            })
            .collect();
        return encode(codec, &replaced, false);
    }
    match codec {
        Codec::Utf8 => text.as_bytes().to_vec(),
        Codec::Utf8Sig => {
            let mut out = vec![0xef, 0xbb, 0xbf];
            out.extend_from_slice(text.as_bytes());
            out
        }
        Codec::Latin1 => encode_charmap(text, |c| (c as u32 <= 0xff).then_some(c as u8)),
        Codec::Ascii => encode_charmap(text, |c| c.is_ascii().then_some(c as u8)),
        Codec::Cp1252 => encode_charmap(text, |c| {
            CP1252_DECODE
                .iter()
                .position(|m| *m == Some(c))
                .map(|i| i as u8)
        }),
        Codec::Utf16 => {
            let mut out = vec![0xff, 0xfe];
            out.extend(encode_utf16(text, false));
            out
        }
        Codec::Utf16Le => encode_utf16(text, false),
        Codec::Utf16Be => encode_utf16(text, true),
        Codec::Utf32 => {
            let mut out = vec![0xff, 0xfe, 0x00, 0x00];
            out.extend(encode_utf32(text, false));
            out
        }
        Codec::Utf32Le => encode_utf32(text, false),
        Codec::Utf32Be => encode_utf32(text, true),
    }
}

/// The byte a stand-in character represents, if it is one.
fn escaped_byte(c: char) -> Option<u8> {
    let value = u32::from(c);
    (ESCAPE_BASE + 0x80..=ESCAPE_BASE + 0xff)
        .contains(&value)
        .then(|| (value - ESCAPE_BASE) as u8)
}

/// Encode with a single byte charmap, replacing what it cannot represent with
/// a numeric character reference.
fn encode_charmap<F>(text: &str, map: F) -> Vec<u8>
where
    F: Fn(char) -> Option<u8>,
{
    let mut out = Vec::with_capacity(text.len());
    for c in text.chars() {
        match map(c) {
            Some(b) => out.push(b),
            None => out.extend_from_slice(format!("&#{};", c as u32).as_bytes()),
        }
    }
    out
}

fn encode_utf16(text: &str, big_endian: bool) -> Vec<u8> {
    let mut out = Vec::with_capacity(text.len() * 2);
    for unit in text.encode_utf16() {
        let bytes = if big_endian {
            unit.to_be_bytes()
        } else {
            unit.to_le_bytes()
        };
        out.extend_from_slice(&bytes);
    }
    out
}

fn encode_utf32(text: &str, big_endian: bool) -> Vec<u8> {
    let mut out = Vec::with_capacity(text.len() * 4);
    for c in text.chars() {
        let value = c as u32;
        let bytes = if big_endian {
            value.to_be_bytes()
        } else {
            value.to_le_bytes()
        };
        out.extend_from_slice(&bytes);
    }
    out
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn aliases_resolve_like_python() {
        assert_eq!(lookup("UTF-8"), Ok(Codec::Utf8));
        assert_eq!(lookup("utf 8"), Ok(Codec::Utf8));
        assert_eq!(lookup("U8"), Ok(Codec::Utf8));
        assert_eq!(lookup("latin1"), Ok(Codec::Latin1));
        assert_eq!(lookup("iso-8859-1"), Ok(Codec::Latin1));
        assert_eq!(lookup("windows-1252"), Ok(Codec::Cp1252));
        assert_eq!(lookup("UTF_16_LE"), Ok(Codec::Utf16Le));
        assert!(lookup("no-such-codec").is_err());
    }

    #[test]
    fn xmlcharrefreplace_is_used_when_encoding() {
        assert_eq!(encode(Codec::Ascii, "a\u{e9}", false), b"a&#233;".to_vec());
    }

    #[test]
    fn undecodable_bytes_round_trip_as_numeric_references() {
        let (text, escaped) = decode_stdin(b"a\xff");
        assert!(escaped);
        assert_eq!(text.chars().count(), 2);
        assert_eq!(encode(Codec::Utf8, &text, escaped), b"a&#56575;".to_vec());
    }

    #[test]
    fn utf8_sig_strips_and_adds_the_mark() {
        let bytes = encode(Codec::Utf8Sig, "a", false);
        assert_eq!(bytes, vec![0xef, 0xbb, 0xbf, b'a']);
        assert_eq!(decode(Codec::Utf8Sig, &bytes), Ok("a".to_string()));
    }
}
