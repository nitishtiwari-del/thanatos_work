//! The codecs that sqlfmt uses to read and write files.
//!
//! The original program reads and writes files with python's codecs; this
//! module implements the codecs that a user can select with the `--encoding`
//! option, with the same names, aliases, byte-order marks, and errors.

use crate::exception::SqlfmtError;

/// The error raised while decoding a file: the bytes that failed, the
/// position of the first byte that failed, and the reason.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct DecodeError {
    pub object: Vec<u8>,
    pub start: usize,
    pub reason: String,
}

/// A codec.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Encoding {
    Utf8,
    /// Utf-8 with a byte-order mark, which the codec consumes.
    Utf8Sig,
    /// Utf-16 with an automatic byte order, taken from a leading byte-order
    /// mark, or little-endian if there is no mark.
    Utf16,
    Utf16Le,
    Utf16Be,
    Utf32,
    Utf32Le,
    Utf32Be,
    Ascii,
    /// ISO-8859-1, which python calls latin-1.
    Latin1,
    Cp1250,
    Cp1252,
    /// The other single- and multi-byte codecs that python supports, which the
    /// encoding_rs crate implements with the same character mappings.
    Other(&'static encoding_rs::Encoding),
}

impl Encoding {
    /// Looks up a codec by the name (or alias) that the user passed.  Names
    /// are normalized the way python normalizes codec names: lowercased,
    /// with spaces and dashes replaced by underscores.
    pub fn lookup(name: &str) -> Result<Self, String> {
        let normalized: String = name
            .to_lowercase()
            .chars()
            .map(|c| match c {
                ' ' | '-' => '_',
                other => other,
            })
            .collect();
        Ok(match normalized.as_str() {
            "utf_8" | "utf8" | "u8" | "utf" => Self::Utf8,
            "utf_8_sig" | "utf8_sig" => Self::Utf8Sig,
            "utf_16" | "utf16" | "u16" => Self::Utf16,
            "utf_16_le" | "utf16le" | "utf_16le" => Self::Utf16Le,
            "utf_16_be" | "utf16be" | "utf_16be" => Self::Utf16Be,
            "utf_32" | "utf32" | "u32" => Self::Utf32,
            "utf_32_le" | "utf32le" | "utf_32le" => Self::Utf32Le,
            "utf_32_be" | "utf32be" | "utf_32be" => Self::Utf32Be,
            "ascii" | "us_ascii" | "usascii" => Self::Ascii,
            "latin_1" | "latin1" | "latin" | "l1" | "iso8859_1" | "iso_8859_1"
            | "iso_8859_1_1988" | "iso_ir_100" | "8859" | "8859_1" => Self::Latin1,
            "cp1250" | "windows_1250" => Self::Cp1250,
            "cp1252" | "windows_1252" => Self::Cp1252,
            _ => return lookup_other(&normalized),
        })
    }

    /// True for the utf codecs, which are the codecs that can carry a
    /// byte-order mark.
    fn is_utf(self) -> bool {
        matches!(
            self,
            Self::Utf8
                | Self::Utf8Sig
                | Self::Utf16
                | Self::Utf16Le
                | Self::Utf16Be
                | Self::Utf32
                | Self::Utf32Le
                | Self::Utf32Be
        )
    }

    /// The decoded byte-order marks that a file with this encoding may start
    /// with, in the order the original program checks them.
    ///
    /// The marks of the codecs that select their own byte order decode to the
    /// empty string, since those codecs consume the mark while decoding.
    pub fn bom_strings(self) -> &'static [&'static str] {
        match self {
            Self::Utf8 | Self::Utf16Le | Self::Utf16Be | Self::Utf32Le | Self::Utf32Be => {
                &["\u{feff}"]
            }
            Self::Utf16 | Self::Utf32 => &["", ""],
            Self::Utf8Sig
            | Self::Ascii
            | Self::Latin1
            | Self::Cp1250
            | Self::Cp1252
            | Self::Other(_) => &[],
        }
    }

    /// Whether a byte-order mark is detected for this encoding, which is
    /// every utf encoding except utf-8-sig.
    pub fn detects_bom(self) -> bool {
        self.is_utf() && self != Self::Utf8Sig
    }

    /// Decodes the bytes of a file into a string.
    pub fn decode(self, bytes: &[u8]) -> Result<String, DecodeError> {
        match self {
            Self::Ascii => decode_ascii(bytes),
            Self::Latin1 => Ok(bytes.iter().map(|b| *b as char).collect()),
            Self::Other(encoding) => {
                let (text, _, _) = encoding.decode(bytes);
                Ok(text.into_owned())
            }
            Self::Cp1250 => Ok(bytes.iter().map(|b| cp1250_char(*b)).collect()),
            Self::Cp1252 => Ok(bytes.iter().map(|b| cp1252_char(*b)).collect()),
            Self::Utf8 | Self::Utf8Sig => {
                if self == Self::Utf8Sig && bytes.starts_with(&[0xEF, 0xBB, 0xBF]) {
                    return decode_utf8(&bytes[3..]);
                }
                decode_utf8(bytes)
            }
            Self::Utf16 => {
                let (rest, le) = split_bom16(bytes);
                decode_utf16(rest, le)
            }
            Self::Utf16Le => decode_utf16(bytes, true),
            Self::Utf16Be => decode_utf16(bytes, false),
            Self::Utf32 => {
                let (rest, le) = split_bom32(bytes);
                decode_utf32(rest, le)
            }
            Self::Utf32Le => decode_utf32(bytes, true),
            Self::Utf32Be => decode_utf32(bytes, false),
        }
    }

    /// Encodes a string into the bytes of a file.
    pub fn encode(self, text: &str) -> Vec<u8> {
        match self {
            Self::Ascii => text
                .chars()
                .map(|c| if c.is_ascii() { c as u8 } else { b'?' })
                .collect(),
            Self::Other(encoding) => {
                let (bytes, _, _) = encoding.encode(text);
                bytes.into_owned()
            }
            Self::Latin1 => text
                .chars()
                .map(|c| if (c as u32) < 256 { c as u8 } else { b'?' })
                .collect(),
            Self::Cp1250 => text.chars().map(cp1250_byte).collect(),
            Self::Cp1252 => text.chars().map(cp1252_byte).collect(),
            Self::Utf8 => text.as_bytes().to_vec(),
            Self::Utf8Sig => {
                let mut out = vec![0xEF, 0xBB, 0xBF];
                out.extend_from_slice(text.as_bytes());
                out
            }
            Self::Utf16 | Self::Utf16Le | Self::Utf16Be => {
                let mut units: Vec<u16> = text.encode_utf16().collect();
                if self == Self::Utf16 {
                    units.insert(0, 0xFEFF);
                }
                encode_units16(&units, self != Self::Utf16Be)
            }
            Self::Utf32 | Self::Utf32Le | Self::Utf32Be => {
                let mut units: Vec<u32> = text.chars().map(|c| c as u32).collect();
                if self == Self::Utf32 {
                    units.insert(0, 0xFEFF);
                }
                encode_units32(&units, self != Self::Utf32Be)
            }
        }
    }
}

/// Splits a 2-byte byte-order mark from the front of `bytes`, returning the
/// rest and whether the mark selects little-endian order.
fn split_bom16(bytes: &[u8]) -> (&[u8], bool) {
    if bytes.starts_with(&[0xFF, 0xFE]) {
        (&bytes[2..], true)
    } else if bytes.starts_with(&[0xFE, 0xFF]) {
        (&bytes[2..], false)
    } else {
        // without a mark, little-endian is assumed
        (bytes, true)
    }
}

/// Splits a 4-byte byte-order mark from the front of `bytes`.
fn split_bom32(bytes: &[u8]) -> (&[u8], bool) {
    if bytes.starts_with(&[0xFF, 0xFE, 0x00, 0x00]) {
        (&bytes[4..], true)
    } else if bytes.starts_with(&[0x00, 0x00, 0xFE, 0xFF]) {
        (&bytes[4..], false)
    } else {
        (bytes, true)
    }
}

fn decode_ascii(bytes: &[u8]) -> Result<String, DecodeError> {
    let mut out = String::with_capacity(bytes.len());
    for (i, b) in bytes.iter().enumerate() {
        if b.is_ascii() {
            out.push(*b as char);
        } else {
            return Err(DecodeError {
                object: bytes.to_vec(),
                start: i,
                reason: "ordinal not in range(128)".to_owned(),
            });
        }
    }
    Ok(out)
}

/// A strict utf-8 decoder that reports the bytes and the position that
/// failed, the way python's utf-8 codec does.
fn decode_utf8(bytes: &[u8]) -> Result<String, DecodeError> {
    match std::str::from_utf8(bytes) {
        Ok(text) => Ok(text.to_owned()),
        Err(e) => {
            let start = e.valid_up_to();
            let reason = match e.error_len() {
                None => "unexpected end of data".to_owned(),
                Some(1) => "invalid start byte".to_owned(),
                Some(_) => "invalid continuation byte".to_owned(),
            };
            Err(DecodeError {
                object: bytes.to_vec(),
                start,
                reason,
            })
        }
    }
}

/// Decodes utf-16 bytes; `le` says whether the bytes are little-endian.
fn decode_utf16(bytes: &[u8], le: bool) -> Result<String, DecodeError> {
    if !bytes.len().is_multiple_of(2) {
        return Err(DecodeError {
            object: bytes.to_vec(),
            start: bytes.len().saturating_sub(1),
            reason: "truncated data".to_owned(),
        });
    }
    let units: Vec<u16> = bytes
        .as_chunks::<2>()
        .0
        .iter()
        .map(|pair| {
            if le {
                u16::from_le_bytes([pair[0], pair[1]])
            } else {
                u16::from_be_bytes([pair[0], pair[1]])
            }
        })
        .collect();
    let mut out = String::with_capacity(units.len());
    let mut idx = 0;
    while idx < units.len() {
        let unit = units[idx];
        if (0xD800..0xDC00).contains(&unit) {
            match units.get(idx + 1) {
                Some(next) if (0xDC00..0xE000).contains(next) => {
                    let c = 0x10000 + ((unit as u32 - 0xD800) << 10) + (next - 0xDC00) as u32;
                    match char::from_u32(c) {
                        Some(c) => out.push(c),
                        None => {
                            return Err(DecodeError {
                                object: bytes.to_vec(),
                                start: idx * 2,
                                reason: "code point not in range(0x110000)".to_owned(),
                            })
                        }
                    }
                    idx += 2;
                }
                _ => {
                    return Err(DecodeError {
                        object: bytes.to_vec(),
                        start: idx * 2,
                        reason: "truncated data".to_owned(),
                    })
                }
            }
        } else if (0xDC00..0xE000).contains(&unit) {
            return Err(DecodeError {
                object: bytes.to_vec(),
                start: idx * 2,
                reason: "unexpected data in chunk".to_owned(),
            });
        } else {
            out.push(char::from_u32(unit as u32).unwrap_or(char::REPLACEMENT_CHARACTER));
            idx += 1;
        }
    }
    Ok(out)
}

/// Decodes utf-32 bytes; `le` says whether the bytes are little-endian.
fn decode_utf32(bytes: &[u8], le: bool) -> Result<String, DecodeError> {
    if !bytes.len().is_multiple_of(4) {
        return Err(DecodeError {
            object: bytes.to_vec(),
            start: bytes.len().saturating_sub(4),
            reason: "truncated data".to_owned(),
        });
    }
    let mut out = String::with_capacity(bytes.len() / 4);
    for (i, chunk) in bytes.as_chunks::<4>().0.iter().enumerate() {
        let value = if le {
            u32::from_le_bytes([chunk[0], chunk[1], chunk[2], chunk[3]])
        } else {
            u32::from_be_bytes([chunk[0], chunk[1], chunk[2], chunk[3]])
        };
        match char::from_u32(value).filter(|_| value != 0) {
            Some(c) => out.push(c),
            None => {
                return Err(DecodeError {
                    object: bytes.to_vec(),
                    start: i * 4,
                    reason: "code point not in range(0x110000)".to_owned(),
                })
            }
        }
    }
    Ok(out)
}

fn encode_units16(units: &[u16], le: bool) -> Vec<u8> {
    units
        .iter()
        .flat_map(|u| if le { u.to_le_bytes() } else { u.to_be_bytes() })
        .collect()
}

fn encode_units32(units: &[u32], le: bool) -> Vec<u8> {
    units
        .iter()
        .flat_map(|u| if le { u.to_le_bytes() } else { u.to_be_bytes() })
        .collect()
}

/// The character that a byte maps to in cp1250.  Bytes that the codec does
/// not define map to U+FFFE, which is what the original program produces.
fn cp1250_char(byte: u8) -> char {
    if byte.is_ascii() {
        byte as char
    } else {
        CP1250_TABLE[(byte - 128) as usize].unwrap_or('\u{FFFE}')
    }
}

fn cp1250_byte(c: char) -> u8 {
    if c.is_ascii() {
        c as u8
    } else {
        CP1250_TABLE
            .iter()
            .position(|x| *x == Some(c))
            .map(|i| (i + 128) as u8)
            .unwrap_or(b'?')
    }
}

/// The character that a byte maps to in cp1252.
fn cp1252_char(byte: u8) -> char {
    if byte.is_ascii() {
        byte as char
    } else {
        CP1252_TABLE[(byte - 128) as usize].unwrap_or('\u{FFFE}')
    }
}

fn cp1252_byte(c: char) -> u8 {
    if c.is_ascii() {
        c as u8
    } else {
        CP1252_TABLE
            .iter()
            .position(|x| *x == Some(c))
            .map(|i| (i + 128) as u8)
            .unwrap_or(b'?')
    }
}

/// The decoding table for cp1250, for the bytes 0x80-0xff.
const CP1250_TABLE: [Option<char>; 128] = [
    Some('\u{20AC}'),
    None,
    Some('\u{201A}'),
    None,
    Some('\u{201E}'),
    Some('\u{2026}'),
    Some('\u{2020}'),
    Some('\u{2021}'),
    None,
    Some('\u{2030}'),
    Some('\u{0160}'),
    Some('\u{2039}'),
    Some('\u{015A}'),
    Some('\u{0164}'),
    Some('\u{017D}'),
    Some('\u{0179}'),
    None,
    Some('\u{2018}'),
    Some('\u{2019}'),
    Some('\u{201C}'),
    Some('\u{201D}'),
    Some('\u{2022}'),
    Some('\u{2013}'),
    Some('\u{2014}'),
    None,
    Some('\u{2122}'),
    Some('\u{0161}'),
    Some('\u{203A}'),
    Some('\u{015B}'),
    Some('\u{0165}'),
    Some('\u{017E}'),
    Some('\u{017A}'),
    Some('\u{00A0}'),
    Some('\u{02C7}'),
    Some('\u{02D8}'),
    Some('\u{0141}'),
    Some('\u{00A4}'),
    Some('\u{0104}'),
    Some('\u{00A6}'),
    Some('\u{00A7}'),
    Some('\u{00A8}'),
    Some('\u{00A9}'),
    Some('\u{015E}'),
    Some('\u{00AB}'),
    Some('\u{00AC}'),
    Some('\u{00AD}'),
    Some('\u{00AE}'),
    Some('\u{017B}'),
    Some('\u{00B0}'),
    Some('\u{00B1}'),
    Some('\u{02DB}'),
    Some('\u{0142}'),
    Some('\u{00B4}'),
    Some('\u{00B5}'),
    Some('\u{00B6}'),
    Some('\u{00B7}'),
    Some('\u{00B8}'),
    Some('\u{0105}'),
    Some('\u{015F}'),
    Some('\u{00BB}'),
    Some('\u{013D}'),
    Some('\u{02DD}'),
    Some('\u{013E}'),
    Some('\u{017C}'),
    Some('\u{0154}'),
    Some('\u{00C1}'),
    Some('\u{00C2}'),
    Some('\u{0102}'),
    Some('\u{00C4}'),
    Some('\u{0139}'),
    Some('\u{0106}'),
    Some('\u{00C7}'),
    Some('\u{010C}'),
    Some('\u{00C9}'),
    Some('\u{0118}'),
    Some('\u{00CB}'),
    Some('\u{011A}'),
    Some('\u{00CD}'),
    Some('\u{00CE}'),
    Some('\u{010E}'),
    Some('\u{0110}'),
    Some('\u{0143}'),
    Some('\u{0147}'),
    Some('\u{00D3}'),
    Some('\u{00D4}'),
    Some('\u{0150}'),
    Some('\u{00D6}'),
    Some('\u{00D7}'),
    Some('\u{0158}'),
    Some('\u{016E}'),
    Some('\u{00DA}'),
    Some('\u{0170}'),
    Some('\u{00DC}'),
    Some('\u{00DD}'),
    Some('\u{0162}'),
    Some('\u{00DF}'),
    Some('\u{0155}'),
    Some('\u{00E1}'),
    Some('\u{00E2}'),
    Some('\u{0103}'),
    Some('\u{00E4}'),
    Some('\u{013A}'),
    Some('\u{0107}'),
    Some('\u{00E7}'),
    Some('\u{010D}'),
    Some('\u{00E9}'),
    Some('\u{0119}'),
    Some('\u{00EB}'),
    Some('\u{011B}'),
    Some('\u{00ED}'),
    Some('\u{00EE}'),
    Some('\u{010F}'),
    Some('\u{0111}'),
    Some('\u{0144}'),
    Some('\u{0148}'),
    Some('\u{00F3}'),
    Some('\u{00F4}'),
    Some('\u{0151}'),
    Some('\u{00F6}'),
    Some('\u{00F7}'),
    Some('\u{0159}'),
    Some('\u{016F}'),
    Some('\u{00FA}'),
    Some('\u{0171}'),
    Some('\u{00FC}'),
    Some('\u{00FD}'),
    Some('\u{0163}'),
    Some('\u{02D9}'),
];

/// The decoding table for cp1252, for the bytes 0x80-0xff.
const CP1252_TABLE: [Option<char>; 128] = [
    Some('\u{20AC}'),
    None,
    Some('\u{201A}'),
    Some('\u{0192}'),
    Some('\u{201E}'),
    Some('\u{2026}'),
    Some('\u{2020}'),
    Some('\u{2021}'),
    Some('\u{02C6}'),
    Some('\u{2030}'),
    Some('\u{0160}'),
    Some('\u{2039}'),
    Some('\u{0152}'),
    None,
    Some('\u{017D}'),
    None,
    None,
    Some('\u{2018}'),
    Some('\u{2019}'),
    Some('\u{201C}'),
    Some('\u{201D}'),
    Some('\u{2022}'),
    Some('\u{2013}'),
    Some('\u{2014}'),
    Some('\u{02DC}'),
    Some('\u{2122}'),
    Some('\u{0161}'),
    Some('\u{203A}'),
    Some('\u{0153}'),
    None,
    Some('\u{017E}'),
    Some('\u{0178}'),
    Some('\u{00A0}'),
    Some('\u{00A1}'),
    Some('\u{00A2}'),
    Some('\u{00A3}'),
    Some('\u{00A4}'),
    Some('\u{00A5}'),
    Some('\u{00A6}'),
    Some('\u{00A7}'),
    Some('\u{00A8}'),
    Some('\u{00A9}'),
    Some('\u{00AA}'),
    Some('\u{00AB}'),
    Some('\u{00AC}'),
    Some('\u{00AD}'),
    Some('\u{00AE}'),
    Some('\u{00AF}'),
    Some('\u{00B0}'),
    Some('\u{00B1}'),
    Some('\u{00B2}'),
    Some('\u{00B3}'),
    Some('\u{00B4}'),
    Some('\u{00B5}'),
    Some('\u{00B6}'),
    Some('\u{00B7}'),
    Some('\u{00B8}'),
    Some('\u{00B9}'),
    Some('\u{00BA}'),
    Some('\u{00BB}'),
    Some('\u{00BC}'),
    Some('\u{00BD}'),
    Some('\u{00BE}'),
    Some('\u{00BF}'),
    Some('\u{00C0}'),
    Some('\u{00C1}'),
    Some('\u{00C2}'),
    Some('\u{00C3}'),
    Some('\u{00C4}'),
    Some('\u{00C5}'),
    Some('\u{00C6}'),
    Some('\u{00C7}'),
    Some('\u{00C8}'),
    Some('\u{00C9}'),
    Some('\u{00CA}'),
    Some('\u{00CB}'),
    Some('\u{00CC}'),
    Some('\u{00CD}'),
    Some('\u{00CE}'),
    Some('\u{00CF}'),
    Some('\u{00D0}'),
    Some('\u{00D1}'),
    Some('\u{00D2}'),
    Some('\u{00D3}'),
    Some('\u{00D4}'),
    Some('\u{00D5}'),
    Some('\u{00D6}'),
    Some('\u{00D7}'),
    Some('\u{00D8}'),
    Some('\u{00D9}'),
    Some('\u{00DA}'),
    Some('\u{00DB}'),
    Some('\u{00DC}'),
    Some('\u{00DD}'),
    Some('\u{00DE}'),
    Some('\u{00DF}'),
    Some('\u{00E0}'),
    Some('\u{00E1}'),
    Some('\u{00E2}'),
    Some('\u{00E3}'),
    Some('\u{00E4}'),
    Some('\u{00E5}'),
    Some('\u{00E6}'),
    Some('\u{00E7}'),
    Some('\u{00E8}'),
    Some('\u{00E9}'),
    Some('\u{00EA}'),
    Some('\u{00EB}'),
    Some('\u{00EC}'),
    Some('\u{00ED}'),
    Some('\u{00EE}'),
    Some('\u{00EF}'),
    Some('\u{00F0}'),
    Some('\u{00F1}'),
    Some('\u{00F2}'),
    Some('\u{00F3}'),
    Some('\u{00F4}'),
    Some('\u{00F5}'),
    Some('\u{00F6}'),
    Some('\u{00F7}'),
    Some('\u{00F8}'),
    Some('\u{00F9}'),
    Some('\u{00FA}'),
    Some('\u{00FB}'),
    Some('\u{00FC}'),
    Some('\u{00FD}'),
    Some('\u{00FE}'),
    Some('\u{00FF}'),
];

/// Looks up one of the codecs that the encoding_rs crate implements, by the
/// names that python uses for them.
fn lookup_other(normalized: &str) -> Result<Encoding, String> {
    let encoding = match normalized {
        "big5" | "big5_tw" | "cp950" => encoding_rs::BIG5,
        "gbk" | "cp936" | "ms936" => encoding_rs::GBK,
        "gb2312" | "gb_2312" | "gb_2312_80" | "gb18030" => encoding_rs::GB18030,
        "shift_jis" | "sjis" | "cp932" | "ms932" | "ms_kanji" => encoding_rs::SHIFT_JIS,
        "euc_jp" => encoding_rs::EUC_JP,
        "iso2022_jp" | "iso2022jp" => encoding_rs::ISO_2022_JP,
        "euc_kr" | "korean" | "cp949" => encoding_rs::EUC_KR,
        "koi8_r" => encoding_rs::KOI8_R,
        "koi8_u" => encoding_rs::KOI8_U,
        "mac_roman" | "mac_romanian" | "mac" | "macintosh" => encoding_rs::MACINTOSH,
        "iso8859_2" | "iso_8859_2" | "iso_8859_2_1987" | "iso_ir_101" | "latin2" | "l2" => {
            encoding_rs::ISO_8859_2
        }
        "iso8859_3" | "iso_8859_3" | "latin3" | "l3" => encoding_rs::ISO_8859_3,
        "iso8859_4" | "iso_8859_4" | "latin4" | "l4" => encoding_rs::ISO_8859_4,
        "iso8859_5" | "iso_8859_5" | "iso_ir_144" => encoding_rs::ISO_8859_5,
        "iso8859_6" | "iso_8859_6" | "iso_ir_127" => encoding_rs::ISO_8859_6,
        "iso8859_7" | "iso_8859_7" | "iso_ir_126" | "greek" => encoding_rs::ISO_8859_7,
        "iso8859_8" | "iso_8859_8" | "iso_ir_138" | "hebrew" => encoding_rs::ISO_8859_8,
        "iso8859_10" | "iso_8859_10" | "latin6" | "l6" => encoding_rs::ISO_8859_10,
        "iso8859_13" | "iso_8859_13" | "latin7" | "l7" => encoding_rs::ISO_8859_13,
        "iso8859_14" | "iso_8859_14" | "latin8" | "l8" => encoding_rs::ISO_8859_14,
        "iso8859_15" | "iso_8859_15" | "iso_8859_15_1998" | "iso_ir_203" | "latin9" | "l9" => {
            encoding_rs::ISO_8859_15
        }
        "iso8859_16" | "iso_8859_16" => encoding_rs::ISO_8859_16,
        "cp1251" | "windows_1251" => encoding_rs::WINDOWS_1251,
        "cp1253" | "windows_1253" => encoding_rs::WINDOWS_1253,
        "cp1254" | "windows_1254" => encoding_rs::WINDOWS_1254,
        "cp1255" | "windows_1255" => encoding_rs::WINDOWS_1255,
        "cp1256" | "windows_1256" => encoding_rs::WINDOWS_1256,
        "cp1257" | "windows_1257" => encoding_rs::WINDOWS_1257,
        "cp1258" | "windows_1258" => encoding_rs::WINDOWS_1258,
        "cp866" => encoding_rs::IBM866,
        "cp874" => encoding_rs::WINDOWS_874,
        "maccyrillic" => encoding_rs::X_MAC_CYRILLIC,
        other => return Err(format!("unknown encoding: {other}")),
    };
    Ok(Encoding::Other(encoding))
}

/// The first character of the private use area, which stands in for a byte that
/// could not be decoded.
///
/// The original program reads stdin with the system codec and escapes
/// undecodable bytes into the surrogate range; strings here cannot hold
/// surrogates, so undecodable bytes are mapped into the private use area
/// instead, and mapped back when the result is written to stdout.
const ESCAPED_BYTE: u32 = 0xE000;

/// Decodes the bytes of stdin: valid utf-8 passes through, and each byte that
/// cannot be decoded becomes a private use character, so that the byte can be
/// written back to stdout.
pub fn decode_stdin(bytes: &[u8]) -> String {
    let mut out = String::with_capacity(bytes.len());
    let mut rest = bytes;
    while !rest.is_empty() {
        match std::str::from_utf8(rest) {
            Ok(text) => {
                out.push_str(text);
                break;
            }
            Err(e) => {
                let valid = e.valid_up_to();
                // safety: the valid prefix was decoded successfully
                out.push_str(std::str::from_utf8(&rest[..valid]).unwrap_or_default());
                out.push(char::from_u32(ESCAPED_BYTE + rest[valid] as u32).unwrap_or('\u{fffd}'));
                rest = &rest[valid + 1..];
            }
        }
    }
    out
}

/// Encodes a string for stdout: private use characters that stand in for
/// undecodable bytes are written back as those bytes.
pub fn encode_stdout(text: &str) -> Vec<u8> {
    let mut out: Vec<u8> = Vec::with_capacity(text.len());
    for c in text.chars() {
        let code = c as u32;
        if (ESCAPED_BYTE..ESCAPED_BYTE + 0x100).contains(&code) {
            out.push(code as u8);
        } else {
            let mut buf = [0u8; 4];
            out.extend_from_slice(c.encode_utf8(&mut buf).as_bytes());
        }
    }
    out
}

/// The error that a failed decode raises, as the original program reports it.
pub fn decode_error(path: &std::path::Path, encoding: &str, e: &DecodeError) -> SqlfmtError {
    SqlfmtError::Unicode(format!(
        "Error reading file {}\nFile could not be decoded using {}. Specifically, {} at position \
         {} failed with: {}.\nYou can specify a different encoding by running sqlfmt with the \
         --encoding option. Or set --encoding to 'none' to use the system default encoding. We \
         suggest always using utf-8 for all files.",
        path.display(),
        encoding,
        bytes_repr(&e.object),
        e.start,
        e.reason
    ))
}

/// Renders bytes the way python's repr() renders a bytes literal.
pub fn bytes_repr(bytes: &[u8]) -> String {
    let mut out = String::from("b'");
    for b in bytes {
        match b {
            b'\'' => out.push_str("\\'"),
            b'\\' => out.push_str("\\\\"),
            b'\n' => out.push_str("\\n"),
            b'\r' => out.push_str("\\r"),
            b'\t' => out.push_str("\\t"),
            b if *b < 0x20 || *b == 0x7f => out.push_str(&format!("\\x{b:02x}")),
            b if *b < 0x80 => out.push(*b as char),
            b => out.push_str(&format!("\\x{b:02x}")),
        }
    }
    out.push('\'');
    out
}
