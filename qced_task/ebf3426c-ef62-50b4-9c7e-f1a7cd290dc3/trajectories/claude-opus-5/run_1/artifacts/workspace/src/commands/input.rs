//! Reading and decoding the input of the `insert`, `upsert`, `bulk` and
//! `memory` commands.

use crate::cli::parse::FileArg;
use crate::cli::Error;

pub fn read_input(file: &FileArg) -> Result<Vec<u8>, Error> {
    match file {
        FileArg::Stdin => {
            use std::io::Read;
            let mut buf = Vec::new();
            std::io::stdin()
                .read_to_end(&mut buf)
                .map_err(|e| Error::fail(e.to_string()))?;
            Ok(buf)
        }
        FileArg::Path(path) => {
            std::fs::read(path).map_err(|e| Error::fail(format!("{}: {}", path, e)))
        }
    }
}

/// A Python `UnicodeDecodeError`.
pub struct DecodeError {
    pub message: String,
}

/// Decode bytes the way Python's `TextIOWrapper` would.
pub fn decode(data: &[u8], encoding: &str) -> Result<String, DecodeError> {
    let normalized = encoding.to_lowercase().replace('_', "-");
    match normalized.as_str() {
        "utf-8-sig" => {
            let data = data.strip_prefix(&[0xef, 0xbb, 0xbf]).unwrap_or(data);
            decode_utf8(data)
        }
        "utf-8" | "utf8" => decode_utf8(data),
        "latin-1" | "latin1" | "iso-8859-1" | "l1" | "latin" => {
            Ok(data.iter().map(|b| *b as char).collect())
        }
        other => match encoding_rs::Encoding::for_label(other.as_bytes()) {
            Some(encoding) => {
                let (text, _, _) = encoding.decode(data);
                Ok(text.into_owned())
            }
            None => Err(DecodeError {
                message: format!("unknown encoding: {}", other),
            }),
        },
    }
}

/// Strict UTF-8 decoding with CPython's error messages.
fn decode_utf8(data: &[u8]) -> Result<String, DecodeError> {
    match std::str::from_utf8(data) {
        Ok(text) => Ok(text.to_string()),
        Err(err) => {
            let pos = err.valid_up_to();
            let message = match err.error_len() {
                None => format!(
                    "'utf-8' codec can't decode byte 0x{:02x} in position {}: unexpected end of data",
                    data[pos], pos
                ),
                Some(1) => {
                    let byte = data[pos];
                    // A lead byte that cannot start a sequence, or a lead byte
                    // followed by something that is not a continuation byte.
                    let reason = if (0xc2..=0xf4).contains(&byte) {
                        "invalid continuation byte"
                    } else {
                        "invalid start byte"
                    };
                    format!(
                        "'utf-8' codec can't decode byte 0x{:02x} in position {}: {}",
                        byte, pos, reason
                    )
                }
                Some(len) => format!(
                    "'utf-8' codec can't decode bytes in position {}-{}: invalid continuation byte",
                    pos,
                    pos + len - 1
                ),
            };
            Err(DecodeError { message })
        }
    }
}

/// Split decoded text into lines the way iterating a text file does.
pub fn text_lines(text: &str) -> Vec<String> {
    let mut lines: Vec<String> = Vec::new();
    let mut current = String::new();
    for c in text.chars() {
        current.push(c);
        if c == '\n' {
            lines.push(std::mem::take(&mut current));
        }
    }
    if !current.is_empty() {
        lines.push(current);
    }
    lines
}

/// Python's universal newline translation, applied before CSV parsing.
pub fn normalize_newlines(text: &str) -> String {
    text.replace("\r\n", "\n").replace('\r', "\n")
}
