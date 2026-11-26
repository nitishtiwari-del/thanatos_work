//! Decodes and encodes source files, reproducing the behaviour of Python's
//! codecs (including the text of its decoding errors).

use crate::error::{fatal, FatalError, Result};
use crate::pyutil::bytes_repr;

pub const BOM_UTF8: &[u8] = &[0xef, 0xbb, 0xbf];
pub const BOM_UTF16_LE: &[u8] = &[0xff, 0xfe];
pub const BOM_UTF16_BE: &[u8] = &[0xfe, 0xff];
pub const BOM_UTF32_LE: &[u8] = &[0xff, 0xfe, 0x00, 0x00];
pub const BOM_UTF32_BE: &[u8] = &[0x00, 0x00, 0xfe, 0xff];

/// The codecs this port supports, identified by the normalized name Python
/// would look up.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Codec {
    Utf8,
    Utf8Sig,
    Utf16,
    Utf16Le,
    Utf16Be,
    Utf32,
    Utf32Le,
    Utf32Be,
    Latin1,
    Cp1252,
    Ascii,
}

/// Normalizes an encoding name the way the original does before handing it to
/// Python's `open()`: lowercased, with dashes replaced by underscores.
pub fn normalize_name(encoding: &str) -> String {
    encoding.to_lowercase().replace('-', "_")
}

impl Codec {
    /// Looks up a codec by its normalized name, like Python's `codecs.lookup`.
    /// Python raises LookupError for an unknown name, which the original never
    /// catches.
    pub fn lookup(normalized_name: &str) -> Result<Codec> {
        let codec = match normalized_name {
            "utf_8" | "utf8" | "u8" | "utf" | "cp65001" => Codec::Utf8,
            "utf_8_sig" => Codec::Utf8Sig,
            "utf_16" | "utf16" | "u16" => Codec::Utf16,
            "utf_16_le" | "utf_16le" | "utf16le" => Codec::Utf16Le,
            "utf_16_be" | "utf_16be" | "utf16be" => Codec::Utf16Be,
            "utf_32" | "utf32" | "u32" => Codec::Utf32,
            "utf_32_le" | "utf_32le" | "utf32le" => Codec::Utf32Le,
            "utf_32_be" | "utf_32be" | "utf32be" => Codec::Utf32Be,
            "latin_1" | "latin1" | "latin" | "iso8859_1" | "iso_8859_1" | "8859" | "cp819"
            | "l1" => Codec::Latin1,
            "cp1252" | "windows_1252" => Codec::Cp1252,
            "ascii" | "us_ascii" | "646" => Codec::Ascii,
            other => {
                return fatal(format!("LookupError: unknown encoding: {other}"));
            }
        };
        Ok(codec)
    }

    /// The byte order marks that the original looks for in the decoded text.
    pub fn boms(normalized_name: &str) -> &'static [&'static [u8]] {
        match normalized_name.replace('_', "").as_str() {
            "utf" | "utf8" | "u8" => &[BOM_UTF8],
            "utf16" | "u16" => &[BOM_UTF16_LE, BOM_UTF16_BE],
            "utf16le" => &[BOM_UTF16_LE],
            "utf16be" => &[BOM_UTF16_BE],
            "utf32" | "u32" => &[BOM_UTF32_LE, BOM_UTF32_BE],
            "utf32le" => &[BOM_UTF32_LE],
            "utf32be" => &[BOM_UTF32_BE],
            _ => &[],
        }
    }

    pub fn decode(self, bytes: &[u8]) -> std::result::Result<String, DecodeError> {
        match self {
            Codec::Utf8 => decode_utf8(bytes, "utf-8"),
            Codec::Utf8Sig => {
                let bytes = bytes.strip_prefix(BOM_UTF8).unwrap_or(bytes);
                decode_utf8(bytes, "utf-8-sig")
            }
            Codec::Utf16 => decode_utf16(bytes, None),
            Codec::Utf16Le => decode_utf16(bytes, Some(false)),
            Codec::Utf16Be => decode_utf16(bytes, Some(true)),
            Codec::Utf32 => decode_utf32(bytes, None),
            Codec::Utf32Le => decode_utf32(bytes, Some(false)),
            Codec::Utf32Be => decode_utf32(bytes, Some(true)),
            Codec::Latin1 => Ok(bytes.iter().map(|b| *b as char).collect()),
            Codec::Cp1252 => decode_single_byte(bytes),
            Codec::Ascii => decode_ascii(bytes),
        }
    }

    pub fn encode(self, text: &str) -> Vec<u8> {
        match self {
            Codec::Utf8 => text.as_bytes().to_vec(),
            Codec::Utf8Sig => {
                let mut out = BOM_UTF8.to_vec();
                out.extend_from_slice(text.as_bytes());
                out
            }
            Codec::Utf16 => encode_utf16(text, false, true),
            Codec::Utf16Le => encode_utf16(text, false, false),
            Codec::Utf16Be => encode_utf16(text, true, false),
            Codec::Utf32 => encode_utf32(text, false, true),
            Codec::Utf32Le => encode_utf32(text, false, false),
            Codec::Utf32Be => encode_utf32(text, true, false),
            Codec::Latin1 | Codec::Cp1252 => {
                let (bytes, _, _) = encoding_rs::WINDOWS_1252.encode(text);
                bytes.to_vec()
            }
            Codec::Ascii => text.chars().map(|c| c as u8).collect(),
        }
    }
}

/// The information Python's UnicodeDecodeError carries that the original
/// reports.
#[derive(Clone, Debug)]
pub struct DecodeError {
    pub start: usize,
    pub reason: String,
}

fn decode_utf8(bytes: &[u8], _codec: &str) -> std::result::Result<String, DecodeError> {
    match std::str::from_utf8(bytes) {
        Ok(s) => Ok(s.to_string()),
        Err(e) => {
            let start = e.valid_up_to();
            let reason = match e.error_len() {
                // an incomplete sequence at the end of the input
                None => "unexpected end of data",
                Some(_) => {
                    let first = bytes[start];
                    if !(0xc2..=0xf4).contains(&first) {
                        "invalid start byte"
                    } else {
                        "invalid continuation byte"
                    }
                }
            };
            Err(DecodeError {
                start,
                reason: reason.to_string(),
            })
        }
    }
}

fn decode_utf16(
    bytes: &[u8],
    big_endian: Option<bool>,
) -> std::result::Result<String, DecodeError> {
    let (bytes, big_endian) = match big_endian {
        Some(be) => (bytes, be),
        None => {
            if bytes.starts_with(BOM_UTF16_BE) {
                (&bytes[2..], true)
            } else if bytes.starts_with(BOM_UTF16_LE) {
                (&bytes[2..], false)
            } else {
                (bytes, false)
            }
        }
    };
    if bytes.len() % 2 != 0 {
        return Err(DecodeError {
            start: bytes.len() - 1,
            reason: "truncated data".to_string(),
        });
    }
    let units: Vec<u16> = bytes
        .as_chunks::<2>()
        .0
        .iter()
        .map(|c| {
            if big_endian {
                u16::from_be_bytes([c[0], c[1]])
            } else {
                u16::from_le_bytes([c[0], c[1]])
            }
        })
        .collect();
    String::from_utf16(&units).map_err(|_| DecodeError {
        start: 0,
        reason: "illegal encoding".to_string(),
    })
}

fn decode_utf32(
    bytes: &[u8],
    big_endian: Option<bool>,
) -> std::result::Result<String, DecodeError> {
    let (bytes, big_endian) = match big_endian {
        Some(be) => (bytes, be),
        None => {
            if bytes.starts_with(BOM_UTF32_BE) {
                (&bytes[4..], true)
            } else if bytes.starts_with(BOM_UTF32_LE) {
                (&bytes[4..], false)
            } else {
                (bytes, false)
            }
        }
    };
    if bytes.len() % 4 != 0 {
        return Err(DecodeError {
            start: bytes.len() - bytes.len() % 4,
            reason: "truncated data".to_string(),
        });
    }
    let mut out = String::new();
    for (i, c) in bytes.as_chunks::<4>().0.iter().enumerate() {
        let value = if big_endian {
            u32::from_be_bytes([c[0], c[1], c[2], c[3]])
        } else {
            u32::from_le_bytes([c[0], c[1], c[2], c[3]])
        };
        match char::from_u32(value) {
            Some(c) => out.push(c),
            None => {
                return Err(DecodeError {
                    start: i * 4,
                    reason: "code point not in range(0x110000)".to_string(),
                })
            }
        }
    }
    Ok(out)
}

fn decode_single_byte(bytes: &[u8]) -> std::result::Result<String, DecodeError> {
    let mut out = String::with_capacity(bytes.len());
    for (i, b) in bytes.iter().enumerate() {
        let byte = [*b];
        let (decoded, _, had_errors) = encoding_rs::WINDOWS_1252.decode(&byte);
        if had_errors || decoded.contains('\u{fffd}') {
            return Err(DecodeError {
                start: i,
                reason: "character maps to <undefined>".to_string(),
            });
        }
        out.push_str(&decoded);
    }
    Ok(out)
}

fn decode_ascii(bytes: &[u8]) -> std::result::Result<String, DecodeError> {
    match bytes.iter().position(|b| !b.is_ascii()) {
        None => Ok(String::from_utf8_lossy(bytes).to_string()),
        Some(i) => Err(DecodeError {
            start: i,
            reason: "ordinal not in range(128)".to_string(),
        }),
    }
}

fn encode_utf16(text: &str, big_endian: bool, bom: bool) -> Vec<u8> {
    let mut out = Vec::new();
    if bom {
        out.extend_from_slice(BOM_UTF16_LE);
    }
    for unit in text.encode_utf16() {
        if big_endian {
            out.extend_from_slice(&unit.to_be_bytes());
        } else {
            out.extend_from_slice(&unit.to_le_bytes());
        }
    }
    out
}

fn encode_utf32(text: &str, big_endian: bool, bom: bool) -> Vec<u8> {
    let mut out = Vec::new();
    if bom {
        out.extend_from_slice(BOM_UTF32_LE);
    }
    for c in text.chars() {
        let value = c as u32;
        if big_endian {
            out.extend_from_slice(&value.to_be_bytes());
        } else {
            out.extend_from_slice(&value.to_le_bytes());
        }
    }
    out
}

/// Builds the error the original raises when a file cannot be decoded. The
/// original never catches it, so it aborts the whole run.
pub fn unicode_error(
    path: &std::path::Path,
    encoding: &str,
    bytes: &[u8],
    error: &DecodeError,
) -> FatalError {
    FatalError::new(format!(
        "sqlfmt encountered an error: Error reading file {}\nFile could not be \
         decoded using {}. Specifically, {} \
         at position {} failed with: {}.\nYou can specify a different encoding by \
         running sqlfmt with the --encoding option. Or set --encoding to 'none' to \
         use the system default encoding. We suggest always using utf-8 for all files.",
        path.display(),
        encoding,
        bytes_repr(bytes),
        error.start,
        error.reason
    ))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn normalizes_encoding_names_like_python() {
        assert_eq!("utf_8", normalize_name("UTF-8"));
        assert_eq!("utf_8_sig", normalize_name("utf-8-sig"));
    }

    #[test]
    fn looks_up_the_codecs_python_knows() {
        assert_eq!(Codec::Utf8, Codec::lookup("utf_8").expect("known"));
        assert_eq!(Codec::Utf8Sig, Codec::lookup("utf_8_sig").expect("known"));
        assert_eq!(Codec::Latin1, Codec::lookup("iso8859_1").expect("known"));
        assert!(Codec::lookup("not_a_codec").is_err());
    }

    #[test]
    fn decodes_and_encodes_round_trip() {
        for (codec, text) in [
            (Codec::Utf8, "select ‽\n"),
            (Codec::Utf8Sig, "select 1\n"),
            (Codec::Utf16, "select ‽\n"),
            (Codec::Latin1, "select é\n"),
            (Codec::Ascii, "select 1\n"),
        ] {
            let bytes = codec.encode(text);
            assert_eq!(text, codec.decode(&bytes).expect("decodes"), "{codec:?}");
        }
    }

    #[test]
    fn reports_the_reason_a_file_could_not_be_decoded() {
        let error = Codec::Utf8.decode(b"select \xc3 1").expect_err("invalid");
        assert_eq!(7, error.start);
        assert_eq!("invalid continuation byte", error.reason);

        let error = Codec::Utf8.decode(b"select \xff").expect_err("invalid");
        assert_eq!("invalid start byte", error.reason);

        let error = Codec::Utf8.decode(b"select \xe4\xb8").expect_err("invalid");
        assert_eq!("unexpected end of data", error.reason);
    }

    #[test]
    fn strips_the_byte_order_mark_of_a_utf_8_sig_file() {
        let mut bytes = BOM_UTF8.to_vec();
        bytes.extend_from_slice(b"select 1\n");
        assert_eq!(
            "select 1\n",
            Codec::Utf8Sig.decode(&bytes).expect("decodes")
        );
    }
}
