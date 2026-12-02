//! A hand-written JSON surface that reproduces the exact bytes
//! `JSON.stringify` emits for the value shapes pinolog uses.
//!
//! The standard rendering paths disagree with JavaScript on two points this
//! module controls deliberately: a whole-valued float renders without a
//! fractional part, and negative zero renders as `0`.

/// Render an f64 the way `JSON.stringify` renders a number: a whole value has no
/// fractional part and negative zero folds to `0`.
pub fn js_number(value: f64) -> String {
    if value == 0.0 {
        // Covers both 0.0 and -0.0; JavaScript prints both as "0".
        return "0".to_string();
    }
    if value.fract() == 0.0 && value.abs() < 1e21 {
        return format!("{}", value as i64);
    }
    let mut rendered = format!("{}", value);
    if rendered.contains('e') {
        // Normalise Rust's "1e20" style toward JavaScript's "1e+20"; pinolog
        // never emits such a value, but keep the surface honest.
        rendered = rendered.replace('e', "e+");
    }
    rendered
}

/// Escape and quote a string exactly as `JSON.stringify` quotes it for the
/// ASCII control set and the two mandatory escapes.
pub fn js_string(value: &str) -> String {
    let mut out = String::with_capacity(value.len() + 2);
    out.push('\u{22}');
    for ch in value.chars() {
        match ch {
            '\u{22}' => {
                out.push('\u{5c}');
                out.push('\u{22}');
            }
            '\u{5c}' => {
                out.push('\u{5c}');
                out.push('\u{5c}');
            }
            '\u{0a}' => {
                out.push('\u{5c}');
                out.push('n');
            }
            '\u{0d}' => {
                out.push('\u{5c}');
                out.push('r');
            }
            '\u{09}' => {
                out.push('\u{5c}');
                out.push('t');
            }
            c if (c as u32) < 0x20 => out.push_str(&format!("\u{5c}u{:04x}", c as u32)),
            c => out.push(c),
        }
    }
    out.push('\u{22}');
    out
}

/// One serialized record field value. The string and number variants route
/// through the JavaScript-faithful renderers above.
pub enum Value {
    Str(String),
    Int(i64),
    Num(f64),
}

impl Value {
    pub fn render(&self) -> String {
        match self {
            Value::Str(s) => js_string(s),
            Value::Int(n) => format!("{}", n),
            Value::Num(f) => js_number(*f),
        }
    }
}

/// Serialise an insertion-ordered list of (key, value) pairs as a JSON object,
/// walking the pairs in order so the key order matches the JavaScript object's.
pub fn render_object(pairs: &[(String, Value)]) -> String {
    let mut out = String::new();
    out.push('{');
    for (i, (key, value)) in pairs.iter().enumerate() {
        if i > 0 {
            out.push(',');
        }
        out.push_str(&js_string(key));
        out.push(':');
        out.push_str(&value.render());
    }
    out.push('}');
    out
}
