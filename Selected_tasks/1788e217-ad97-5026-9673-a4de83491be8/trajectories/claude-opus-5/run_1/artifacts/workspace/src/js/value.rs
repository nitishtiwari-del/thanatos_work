//! JavaScript values, as JSON carries them, and `JSON.stringify`.

use super::number::number_to_string;
use super::string::JsString;

/// A JavaScript value. `Undefined` is a member that `JSON.stringify` drops from
/// an object and turns into `null` inside an array.
#[derive(Clone, Debug, Default, PartialEq)]
pub enum Value {
    #[default]
    Undefined,
    Null,
    Bool(bool),
    Num(f64),
    Str(JsString),
    Arr(Vec<Value>),
    Obj(Object),
}

/// An object: its own properties, in insertion order.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Object {
    entries: Vec<(JsString, Value)>,
}

impl Object {
    pub fn new() -> Self {
        Self::default()
    }

    pub fn get(&self, key: &str) -> Option<&Value> {
        self.entries
            .iter()
            .find(|(name, _)| name == key)
            .map(|(_, value)| value)
    }

    pub fn has_own(&self, key: &str) -> bool {
        self.entries.iter().any(|(name, _)| name == key)
    }

    /// Creates or replaces a property, keeping the position of an existing one.
    pub fn set(&mut self, key: &str, value: Value) {
        self.set_js(JsString::from(key), value);
    }

    pub fn set_js(&mut self, key: JsString, value: Value) {
        for entry in &mut self.entries {
            if entry.0 == key {
                entry.1 = value;
                return;
            }
        }
        self.entries.push((key, value));
    }

    pub fn entries(&self) -> &[(JsString, Value)] {
        &self.entries
    }

    /// The property keys in the order `OwnPropertyKeys` produces: array indices
    /// in ascending numeric order first, then the rest in insertion order.
    fn ordered_entries(&self) -> Vec<&(JsString, Value)> {
        let mut indices: Vec<(u32, &(JsString, Value))> = Vec::new();
        let mut rest: Vec<&(JsString, Value)> = Vec::new();
        for entry in &self.entries {
            match array_index(&entry.0) {
                Some(index) => indices.push((index, entry)),
                None => rest.push(entry),
            }
        }
        indices.sort_by_key(|(index, _)| *index);
        indices
            .into_iter()
            .map(|(_, entry)| entry)
            .chain(rest)
            .collect()
    }
}

/// The canonical array index a property name denotes, if it is one.
fn array_index(key: &JsString) -> Option<u32> {
    let text = key.to_utf8();
    if text.is_empty() || (text.len() > 1 && text.starts_with('0')) {
        return None;
    }
    if !text.bytes().all(|byte| byte.is_ascii_digit()) {
        return None;
    }
    match text.parse::<u32>() {
        Ok(index) if index != u32::MAX => Some(index),
        _ => None,
    }
}

impl Value {
    pub fn string(text: &str) -> Value {
        Value::Str(JsString::from(text))
    }

    pub fn number(value: usize) -> Value {
        Value::Num(value as f64)
    }

    /// `!!value`
    pub fn truthy(&self) -> bool {
        match self {
            Value::Undefined | Value::Null => false,
            Value::Bool(value) => *value,
            Value::Num(value) => *value != 0.0 && !value.is_nan(),
            Value::Str(value) => !value.is_empty(),
            Value::Arr(_) | Value::Obj(_) => true,
        }
    }

    /// `value === true`
    pub fn is_true(&self) -> bool {
        matches!(self, Value::Bool(true))
    }

    /// `value === false`
    pub fn is_false(&self) -> bool {
        matches!(self, Value::Bool(false))
    }

    pub fn as_number(&self) -> Option<f64> {
        match self {
            Value::Num(value) => Some(*value),
            _ => None,
        }
    }

    pub fn as_string(&self) -> Option<&JsString> {
        match self {
            Value::Str(value) => Some(value),
            _ => None,
        }
    }

    pub fn is_object(&self) -> bool {
        matches!(self, Value::Obj(_))
    }

    /// `String(value)`
    pub fn to_js_string(&self) -> JsString {
        match self {
            Value::Undefined => JsString::from("undefined"),
            Value::Null => JsString::from("null"),
            Value::Bool(true) => JsString::from("true"),
            Value::Bool(false) => JsString::from("false"),
            Value::Num(value) => JsString::from(number_to_string(*value)),
            Value::Str(value) => value.clone(),
            Value::Arr(items) => {
                let mut out = JsString::new();
                for (index, item) in items.iter().enumerate() {
                    if index > 0 {
                        out.push_str(",");
                    }
                    if !matches!(item, Value::Undefined | Value::Null) {
                        out.push_js(&item.to_js_string());
                    }
                }
                out
            }
            Value::Obj(_) => JsString::from("[object Object]"),
        }
    }

    /// `JSON.stringify(value)`; `undefined` at the top level has no output.
    pub fn stringify(&self) -> Option<JsString> {
        let mut out = JsString::new();
        if self.write_json(&mut out) {
            Some(out)
        } else {
            None
        }
    }

    fn write_json(&self, out: &mut JsString) -> bool {
        match self {
            Value::Undefined => return false,
            Value::Null => out.push_str("null"),
            Value::Bool(true) => out.push_str("true"),
            Value::Bool(false) => out.push_str("false"),
            Value::Num(value) => {
                if value.is_finite() {
                    out.push_str(&number_to_string(*value));
                } else {
                    out.push_str("null");
                }
            }
            Value::Str(value) => quote_json_string(value, out),
            Value::Arr(items) => {
                out.push_str("[");
                for (index, item) in items.iter().enumerate() {
                    if index > 0 {
                        out.push_str(",");
                    }
                    if !item.write_json(out) {
                        out.push_str("null");
                    }
                }
                out.push_str("]");
            }
            Value::Obj(object) => {
                out.push_str("{");
                let mut first = true;
                for (key, value) in object.ordered_entries() {
                    let mut part = JsString::new();
                    if !value.write_json(&mut part) {
                        continue;
                    }
                    if !first {
                        out.push_str(",");
                    }
                    first = false;
                    quote_json_string(key, out);
                    out.push_str(":");
                    out.push_js(&part);
                }
                out.push_str("}");
            }
        }
        true
    }
}

/// `QuoteJSONString`: the double quoted form of a string, lone surrogates escaped.
fn quote_json_string(value: &JsString, out: &mut JsString) {
    const HEX: &[u8; 16] = b"0123456789abcdef";
    out.push_str("\"");
    let units = value.units();
    let mut index = 0;
    while index < units.len() {
        let unit = units[index];
        match unit {
            0x22 => out.push_str("\\\""),
            0x5c => out.push_str("\\\\"),
            0x08 => out.push_str("\\b"),
            0x09 => out.push_str("\\t"),
            0x0a => out.push_str("\\n"),
            0x0c => out.push_str("\\f"),
            0x0d => out.push_str("\\r"),
            _ => {
                let paired = (0xd800..0xdc00).contains(&unit)
                    && units
                        .get(index + 1)
                        .is_some_and(|&low| (0xdc00..0xe000).contains(&low));
                if unit < 0x20 || ((0xd800..0xe000).contains(&unit) && !paired) {
                    out.push_str("\\u");
                    for shift in [12, 8, 4, 0] {
                        out.push(HEX[((unit >> shift) & 0xf) as usize] as u16);
                    }
                } else if paired {
                    out.push(unit);
                    out.push(units[index + 1]);
                    index += 2;
                    continue;
                } else {
                    out.push(unit);
                }
            }
        }
        index += 1;
    }
    out.push_str("\"");
}

#[cfg(test)]
mod tests {
    use super::{Object, Value};
    use crate::js::string::JsString;

    fn text(value: &Value) -> String {
        value.stringify().unwrap().to_utf8()
    }

    #[test]
    fn stringifies_like_javascript() {
        assert_eq!(text(&Value::Null), "null");
        assert_eq!(text(&Value::Num(f64::INFINITY)), "null");
        assert_eq!(text(&Value::Num(-0.0)), "0");
        assert_eq!(
            text(&Value::string("a\"b\\c\nd\u{1}")),
            "\"a\\\"b\\\\c\\nd\\u0001\""
        );
        assert_eq!(
            text(&Value::Str(JsString::from_units(vec![0xd800, 0x61]))),
            "\"\\ud800a\""
        );
        assert_eq!(
            text(&Value::Arr(vec![Value::Undefined, Value::Bool(true)])),
            "[null,true]"
        );
        let mut object = Object::new();
        object.set("b", Value::Undefined);
        object.set("2", Value::Num(2.0));
        object.set("a", Value::Num(1.0));
        object.set("0", Value::Num(0.0));
        assert_eq!(text(&Value::Obj(object)), "{\"0\":0,\"2\":2,\"a\":1}");
    }
}
