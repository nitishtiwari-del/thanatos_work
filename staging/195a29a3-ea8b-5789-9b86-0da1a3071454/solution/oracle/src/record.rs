//! Record-shaping surface for pinolog, ported from lib/record.js.

use crate::json::Value;
use crate::levels::level_value;

/// One decoded input event.
pub struct Event {
    pub level: String,
    pub msg: String,
    pub elapsed: f64,
}

/// Count UTF-16 code units, exactly as `String.prototype.length` does. An
/// astral-plane character counts as two units; `str::len` (bytes) and
/// `chars().count()` (scalar values) both disagree on the same input.
pub fn utf16_length(text: &str) -> i64 {
    text.encode_utf16().count() as i64
}

/// Build one pino-shaped record as an insertion-ordered pair list: `level`,
/// then the kept bindings in bind order, then `msg`, `msglen`, `elapsed`.
///
/// A binding whose key appears in `redact_paths` is dropped. A redact path that
/// names no binding changes nothing: an absent key stays absent and no null
/// placeholder is written.
pub fn shape(
    event: &Event,
    bindings: &[(String, String)],
    redact_paths: &[String],
) -> Vec<(String, Value)> {
    let mut record: Vec<(String, Value)> = Vec::new();
    let level = level_value(&event.level).unwrap_or(0);
    record.push(("level".to_string(), Value::Int(level)));
    for (key, value) in bindings {
        if !redact_paths.iter().any(|p| p == key) {
            record.push((key.clone(), Value::Str(value.clone())));
        }
    }
    record.push(("msg".to_string(), Value::Str(event.msg.clone())));
    record.push(("msglen".to_string(), Value::Int(utf16_length(&event.msg))));
    record.push(("elapsed".to_string(), Value::Num(event.elapsed)));
    record
}
