//! Python's `codecs` for the encodings the command line accepts.
//!
//! Python's codec registry is the specification here: names are normalized as
//! `encodings.normalize_encoding` does, then looked up in Python's alias table
//! or used directly as an `encodings` module name.

/// The encodings the command line supports.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Encoding {
    Utf8,
    Utf8Sig,
    Latin1,
    Ascii,
    Cp1252,
    Utf16,
    Utf16Le,
    Utf16Be,
    Utf32,
    Utf32Le,
    Utf32Be,
}

/// The `encodings.aliases` entries for the supported encodings. Keys are the
/// normalized alias names; values the `encodings` module names they resolve to.
static ALIASES: &[(&str, &str)] = &[
    ("1252", "cp1252"),
    ("646", "ascii"),
    ("8859", "latin_1"),
    ("ansi_x3.4_1968", "ascii"),
    ("ansi_x3.4_1986", "ascii"),
    ("ansi_x3_4_1968", "ascii"),
    ("cp367", "ascii"),
    ("cp65001", "utf_8"),
    ("cp819", "latin_1"),
    ("csascii", "ascii"),
    ("csisolatin1", "latin_1"),
    ("ibm367", "ascii"),
    ("ibm819", "latin_1"),
    ("iso646_us", "ascii"),
    ("iso8859", "latin_1"),
    ("iso8859_1", "latin_1"),
    ("iso_646.irv_1991", "ascii"),
    ("iso_8859_1", "latin_1"),
    ("iso_8859_1_1987", "latin_1"),
    ("iso_ir_100", "latin_1"),
    ("iso_ir_6", "ascii"),
    ("l1", "latin_1"),
    ("latin", "latin_1"),
    ("latin1", "latin_1"),
    ("u16", "utf_16"),
    ("u32", "utf_32"),
    ("u8", "utf_8"),
    ("unicodebigunmarked", "utf_16_be"),
    ("unicodelittleunmarked", "utf_16_le"),
    ("us", "ascii"),
    ("us_ascii", "ascii"),
    ("utf", "utf_8"),
    ("utf16", "utf_16"),
    ("utf32", "utf_32"),
    ("utf8", "utf_8"),
    ("utf8_ucs2", "utf_8"),
    ("utf8_ucs4", "utf_8"),
    ("utf_16be", "utf_16_be"),
    ("utf_16le", "utf_16_le"),
    ("utf_32be", "utf_32_be"),
    ("utf_32le", "utf_32_le"),
    ("windows_1252", "cp1252"),
];

/// The `encodings` module names, which Python accepts directly.
static MODULE_NAMES: &[(&str, Encoding)] = &[
    ("ascii", Encoding::Ascii),
    ("cp1252", Encoding::Cp1252),
    ("latin_1", Encoding::Latin1),
    ("utf_16", Encoding::Utf16),
    ("utf_16_be", Encoding::Utf16Be),
    ("utf_16_le", Encoding::Utf16Le),
    ("utf_32", Encoding::Utf32),
    ("utf_32_be", Encoding::Utf32Be),
    ("utf_32_le", Encoding::Utf32Le),
    ("utf_8", Encoding::Utf8),
    ("utf_8_sig", Encoding::Utf8Sig),
];

/// Python's `encodings.normalize_encoding`: runs of characters which are
/// neither alphanumeric nor a dot collapse to a single underscore, and
/// non-ASCII characters are dropped. The result is not case-folded here; that
/// happens when the alias table and the module names are consulted, both of
/// which are lower case.
fn normalize_encoding(encoding: &str) -> String {
    let mut chars: Vec<char> = Vec::new();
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
    chars.into_iter().collect()
}

/// Python's `codecs.lookup`, returning the `encodings` module name on success.
pub fn lookup(encoding: &str) -> Option<String> {
    let norm = normalize_encoding(encoding);
    let lower = norm.to_lowercase();
    let module = if let Some((_, module)) = ALIASES.iter().find(|(name, _)| *name == lower) {
        // An alias resolves to its module, which is tried first, with the
        // normalized name as a fallback.
        if is_codec_module(&lower) {
            lower
        } else {
            module.to_string()
        }
    } else if is_codec_module(&lower) {
        lower
    } else {
        return None;
    };
    Some(module)
}

fn is_codec_module(name: &str) -> bool {
    MODULE_NAMES.iter().any(|(module, _)| *module == name)
}

/// The encoding for a name, or `None` for an unknown encoding.
pub fn encoding_for(name: &str) -> Option<Encoding> {
    let module = lookup(name)?;
    MODULE_NAMES
        .iter()
        .find(|(m, _)| *m == module)
        .map(|(_, e)| *e)
}

/// The name Python reports in `UnicodeDecodeError` and `UnicodeEncodeError`
/// messages for an encoding.
fn error_codec_name(encoding: Encoding) -> &'static str {
    match encoding {
        Encoding::Cp1252 => "charmap",
        Encoding::Utf16 => "utf-16",
        Encoding::Utf16Le => "utf-16-le",
        Encoding::Utf16Be => "utf-16-be",
        Encoding::Utf32 => "utf-32",
        Encoding::Utf32Le => "utf-32-le",
        Encoding::Utf32Be => "utf-32-be",
        Encoding::Utf8 | Encoding::Utf8Sig => "utf-8",
        Encoding::Ascii => "ascii",
        Encoding::Latin1 => "latin-1",
    }
}

/// A decode error, formatted as Python formats `UnicodeDecodeError`.
#[derive(Debug)]
pub struct DecodeError {
    pub message: String,
}

impl DecodeError {
    /// A decode error covering a single byte.
    fn byte(encoding: Encoding, byte: u8, position: usize, reason: &str) -> Self {
        DecodeError {
            message: format!(
                "'{}' codec can't decode byte 0x{byte:02x} in position {position}: {reason}",
                error_codec_name(encoding)
            ),
        }
    }

    /// A decode error covering `start..=end`. Python uses the single byte form
    /// when exactly the lead byte had been consumed.
    fn span(encoding: Encoding, start: usize, end: usize, byte: u8, reason: &str) -> Self {
        if end <= start {
            DecodeError::byte(encoding, byte, start, reason)
        } else {
            DecodeError {
                message: format!(
                    "'{}' codec can't decode bytes in position {start}-{end}: {reason}",
                    error_codec_name(encoding)
                ),
            }
        }
    }
}

/// The `cp1252` byte which a code point encodes to, if any.
fn cp1252_encode_char(c: char) -> Option<u8> {
    let code = c as u32;
    if code < 0x80 {
        return Some(code as u8);
    }
    if !(0x80..=0xff).contains(&code) {
        return None;
    }
    match code {
        0x20ac => Some(0x80),
        0x201a | 0x0192 | 0x201e | 0x2026 | 0x2020 | 0x2021 | 0x02c6 | 0x2030 | 0x0160
        | 0x2039 | 0x0152 => Some(code as u8 - 0x80 + 0x82),
        0x20c0..=u32::MAX => None,
        _ => {
            // The remainder of the range maps straight through except for the
            // five bytes which are undefined in `cp1252`.
            let byte = code as u8;
            if matches!(byte, 0x81 | 0x8d | 0x8f | 0x90 | 0x9d) {
                None
            } else {
                Some(byte)
            }
        }
    }
}

/// The character a `cp1252` byte decodes to, or `None` for the undefined ones.
fn cp1252_decode_byte(byte: u8) -> Option<char> {
    match byte {
        0x80 => Some('\u{20ac}'),
        0x82 => Some('\u{201a}'),
        0x83 => Some('\u{192}'),
        0x84 => Some('\u{201e}'),
        0x85 => Some('\u{2026}'),
        0x86 => Some('\u{2020}'),
        0x87 => Some('\u{2021}'),
        0x88 => Some('\u{2c6}'),
        0x89 => Some('\u{2030}'),
        0x8a => Some('\u{160}'),
        0x8b => Some('\u{2039}'),
        0x8c => Some('\u{152}'),
        0x8e => Some('\u{17d}'),
        0x91 => Some('\u{2018}'),
        0x92 => Some('\u{2019}'),
        0x93 => Some('\u{201c}'),
        0x94 => Some('\u{201d}'),
        0x95 => Some('\u{2022}'),
        0x96 => Some('\u{2013}'),
        0x97 => Some('\u{2014}'),
        0x98 => Some('\u{2dc}'),
        0x99 => Some('\u{2122}'),
        0x9a => Some('\u{161}'),
        0x9b => Some('\u{203a}'),
        0x9c => Some('\u{153}'),
        0x9e => Some('\u{17e}'),
        0x9f => Some('\u{178}'),
        0x81 | 0x8d | 0x8f | 0x90 | 0x9d => None,
        _ => Some(byte as char),
    }
}

/// Decode bytes with an encoding, using Python's `strict` error handling.
pub fn decode(encoding: Encoding, bytes: &[u8]) -> Result<String, DecodeError> {
    match encoding {
        Encoding::Latin1 => Ok(bytes.iter().map(|&b| b as char).collect()),
        Encoding::Ascii => {
            for (position, &byte) in bytes.iter().enumerate() {
                if byte >= 0x80 {
                    return Err(DecodeError::byte(
                        Encoding::Ascii,
                        byte,
                        position,
                        "ordinal not in range(128)",
                    ));
                }
            }
            Ok(bytes.iter().map(|&b| b as char).collect())
        }
        Encoding::Cp1252 => {
            let mut out = String::with_capacity(bytes.len());
            for (position, &byte) in bytes.iter().enumerate() {
                match cp1252_decode_byte(byte) {
                    Some(c) => out.push(c),
                    None => {
                        return Err(DecodeError::byte(
                            Encoding::Cp1252,
                            byte,
                            position,
                            "character maps to <undefined>",
                        ))
                    }
                }
            }
            Ok(out)
        }
        Encoding::Utf8 => decode_utf8(bytes, 0),
        Encoding::Utf8Sig => {
            let offset = if bytes.starts_with(&[0xef, 0xbb, 0xbf]) {
                3
            } else {
                0
            };
            decode_utf8(bytes, offset)
        }
        Encoding::Utf16 | Encoding::Utf16Le | Encoding::Utf16Be => {
            let (little, offset) = match encoding {
                Encoding::Utf16 => {
                    if bytes.starts_with(&[0xff, 0xfe]) {
                        (true, 2)
                    } else if bytes.starts_with(&[0xfe, 0xff]) {
                        (false, 2)
                    } else {
                        // Python's `utf-16` defaults to little endian without a BOM.
                        (true, 0)
                    }
                }
                Encoding::Utf16Le => (true, 0),
                _ => (false, 0),
            };
            decode_utf16(bytes, offset, little, error_codec_name(encoding))
        }
        Encoding::Utf32 | Encoding::Utf32Le | Encoding::Utf32Be => {
            let (little, offset) = match encoding {
                Encoding::Utf32 => {
                    if bytes.starts_with(&[0xff, 0xfe, 0x00, 0x00]) {
                        (true, 4)
                    } else if bytes.starts_with(&[0x00, 0x00, 0xfe, 0xff]) {
                        (false, 4)
                    } else {
                        (true, 0)
                    }
                }
                Encoding::Utf32Le => (true, 0),
                _ => (false, 0),
            };
            decode_utf32(bytes, offset, little, error_codec_name(encoding))
        }
    }
}

/// Decode UTF-8 with Python's exact error reporting.
///
/// Python reports the byte position where a sequence started, along with the
/// position of the last byte it had successfully consumed, so a failure on a
/// later continuation byte is reported as a range.
fn decode_utf8(bytes: &[u8], offset: usize) -> Result<String, DecodeError> {
    let mut out = String::with_capacity(bytes.len());
    let mut i = offset;
    while i < bytes.len() {
        let lead = bytes[i];
        if lead < 0x80 {
            out.push(lead as char);
            i += 1;
            continue;
        }
        let length = match lead {
            0xc2..=0xdf => 2,
            0xe0..=0xef => 3,
            0xf0..=0xf4 => 4,
            _ => return Err(DecodeError::byte(Encoding::Utf8, lead, i, "invalid start byte")),
        };
        // Collect the continuation bytes, reporting errors exactly where
        // Python's decoder does.
        let mut consumed = 0;
        let mut code: u32 = 0;
        for j in 1..length {
            match bytes.get(i + j) {
                None => {
                    // The sequence is truncated: `consumed` bytes were valid.
                    return Err(DecodeError::span(
                        Encoding::Utf8,
                        i,
                        i + consumed,
                        lead,
                        "unexpected end of data",
                    ));
                }
                Some(&c) => {
                    if c & 0xc0 != 0x80 {
                        return Err(DecodeError::span(
                            Encoding::Utf8,
                            i,
                            i + consumed,
                            lead,
                            "invalid continuation byte",
                        ));
                    }
                    // The lead byte constrains the first continuation byte so
                    // that overlong encodings and surrogates are rejected.
                    if j == 1 {
                        let out_of_range = match lead {
                            0xe0 => c < 0xa0,
                            0xed => c > 0x9f,
                            0xf0 => c < 0x90,
                            0xf4 => c > 0x8f,
                            _ => false,
                        };
                        if out_of_range {
                            return Err(DecodeError::span(
                                Encoding::Utf8,
                                i,
                                i + consumed,
                                lead,
                                "invalid continuation byte",
                            ));
                        }
                    }
                    code = (code << 8) | (c & 0x3f) as u32;
                    consumed = j;
                }
            }
        }
        code |= match length {
            2 => (lead & 0x1f) as u32 * 64,
            3 => (lead & 0x0f) as u32 * 4096,
            _ => (lead & 0x07) as u32 * 262144,
        };
        out.push(char::from_u32(code).unwrap());
        i += length;
    }
    Ok(out)
}

/// Decode UTF-16 with Python's error reporting.
fn decode_utf16(
    bytes: &[u8],
    offset: usize,
    little: bool,
    codec_name: &str,
) -> Result<String, DecodeError> {
    let error_encoding = if little {
        Encoding::Utf16Le
    } else {
        Encoding::Utf16Be
    };
    let mut out = String::new();
    let mut i = offset;
    let read_unit = |bytes: &[u8], i: usize, little: bool| -> u16 {
        if little {
            u16::from_le_bytes([bytes[i], bytes[i + 1]])
        } else {
            u16::from_be_bytes([bytes[i], bytes[i + 1]])
        }
    };
    while i < bytes.len() {
        if i + 1 >= bytes.len() {
            // A trailing partial code unit.
            return Err(DecodeError::byte(
                error_encoding,
                bytes[i],
                i,
                "truncated data",
            ));
        }
        let unit = read_unit(bytes, i, little);
        if (0xd800..0xdc00).contains(&unit) {
            // A high surrogate: a low surrogate must follow.
            if i + 3 >= bytes.len() {
                return Err(DecodeError::span(
                    error_encoding,
                    i,
                    i + 1,
                    bytes[i],
                    "unexpected end of data",
                ));
            }
            let low = read_unit(bytes, i + 2, little);
            if !(0xdc00..0xe000).contains(&low) {
                return Err(DecodeError::span(
                    error_encoding,
                    i,
                    i + 1,
                    bytes[i],
                    "illegal UTF-16 surrogate",
                ));
            }
            let code = 0x10000 + (((unit as u32) - 0xd800) << 10) + ((low as u32) - 0xdc00);
            out.push(char::from_u32(code).unwrap());
            i += 4;
        } else if (0xdc00..0xe000).contains(&unit) {
            // A low surrogate cannot start a code point.
            return Err(DecodeError::span(
                error_encoding,
                i,
                i + 1,
                bytes[i],
                "illegal encoding",
            ));
        } else {
            out.push(char::from_u32(unit as u32).unwrap());
            i += 2;
        }
    }
    Ok(out)
}

/// Decode UTF-32 with Python's error reporting.
fn decode_utf32(
    bytes: &[u8],
    offset: usize,
    little: bool,
    _codec_name: &str,
) -> Result<String, DecodeError> {
    let error_encoding = if little {
        Encoding::Utf32Le
    } else {
        Encoding::Utf32Be
    };
    let mut out = String::new();
    let mut i = offset;
    while i < bytes.len() {
        if i + 3 >= bytes.len() {
            return Err(DecodeError::span(
                error_encoding,
                i,
                bytes.len() - 1,
                bytes[i],
                "truncated data",
            ));
        }
        let chunk = [bytes[i], bytes[i + 1], bytes[i + 2], bytes[i + 3]];
        let code = if little {
            u32::from_le_bytes(chunk)
        } else {
            u32::from_be_bytes(chunk)
        };
        if (0xd800..0xe000).contains(&code) {
            return Err(DecodeError::span(
                error_encoding,
                i,
                i + 3,
                bytes[i],
                "code point in surrogate code point range(0xd800, 0xe000)",
            ));
        }
        if code >= 0x110000 {
            return Err(DecodeError::span(
                error_encoding,
                i,
                i + 3,
                bytes[i],
                "code point not in range(0x110000)",
            ));
        }
        out.push(char::from_u32(code).unwrap());
        i += 4;
    }
    Ok(out)
}

/// Encode text with an encoding, using the `xmlcharrefreplace` error handler
/// that Python-Markdown uses for output.
pub fn encode(encoding: Encoding, text: &str) -> Vec<u8> {
    let mut out = Vec::with_capacity(text.len());
    match encoding {
        Encoding::Utf8 => {
            for c in text.chars() {
                push_utf8(&mut out, c);
            }
        }
        Encoding::Utf8Sig => {
            out.extend_from_slice(&[0xef, 0xbb, 0xbf]);
            for c in text.chars() {
                push_utf8(&mut out, c);
            }
        }
        Encoding::Latin1 => {
            for c in text.chars() {
                let code = c as u32;
                if code <= 0xff {
                    out.push(code as u8);
                } else {
                    out.extend_from_slice(&xmlcharref(c));
                }
            }
        }
        Encoding::Ascii => {
            for c in text.chars() {
                let code = c as u32;
                if code < 0x80 {
                    out.push(code as u8);
                } else {
                    out.extend_from_slice(&xmlcharref(c));
                }
            }
        }
        Encoding::Cp1252 => {
            for c in text.chars() {
                match cp1252_encode_char(c) {
                    Some(byte) => out.push(byte),
                    None => out.extend_from_slice(&xmlcharref(c)),
                }
            }
        }
        Encoding::Utf16 | Encoding::Utf16Le | Encoding::Utf16Be => {
            if matches!(encoding, Encoding::Utf16) {
                // Python's `utf-16` encoder always writes a little endian BOM.
                out.extend_from_slice(&[0xff, 0xfe]);
            }
            for c in text.chars() {
                let mut buf = [0u16; 2];
                for unit in c.encode_utf16(&mut buf).iter() {
                    if matches!(encoding, Encoding::Utf16Be) {
                        out.extend_from_slice(&unit.to_be_bytes());
                    } else {
                        out.extend_from_slice(&unit.to_le_bytes());
                    }
                }
            }
        }
        Encoding::Utf32 | Encoding::Utf32Le | Encoding::Utf32Be => {
            if matches!(encoding, Encoding::Utf32) {
                out.extend_from_slice(&[0xff, 0xfe, 0x00, 0x00]);
            }
            for c in text.chars() {
                let code = c as u32;
                let bytes = if matches!(encoding, Encoding::Utf32Be) {
                    code.to_be_bytes()
                } else {
                    code.to_le_bytes()
                };
                out.extend_from_slice(&bytes);
            }
        }
    }
    out
}

fn xmlcharref(c: char) -> Vec<u8> {
    format!("&#{};", c as u32).into_bytes()
}

fn push_utf8(out: &mut Vec<u8>, c: char) {
    let mut buf = [0u8; 4];
    out.extend_from_slice(c.encode_utf8(&mut buf).as_bytes());
}
