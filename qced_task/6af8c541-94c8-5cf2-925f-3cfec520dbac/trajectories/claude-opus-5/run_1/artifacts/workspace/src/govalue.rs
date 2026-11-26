//! The runtime value model and Go's formatting of those values.

use std::cmp::Ordering;
use std::collections::BTreeMap;
use std::fmt::Write as _;
use std::rc::Rc;

use crate::gotime::{self, Location, Time};
use crate::types::Type;

/// A map with string keys, like `map[string]interface {}`. Iteration is
/// ordered, which matches how Go's `fmt` prints maps.
pub type StringMap = BTreeMap<String, Value>;

/// A map with `interface {}` keys. Go's map order is unspecified, so entries
/// keep insertion order and are sorted on demand for printing.
#[derive(Clone, Debug, Default)]
pub struct AnyMap {
    entries: Vec<(Value, Value)>,
}

impl AnyMap {
    pub fn new() -> Self {
        AnyMap {
            entries: Vec::new(),
        }
    }

    pub fn get(&self, key: &Value) -> Option<&Value> {
        self.entries
            .iter()
            .find(|(k, _)| go_identical(k, key))
            .map(|(_, v)| v)
    }

    pub fn insert(&mut self, key: Value, value: Value) {
        match self.entries.iter_mut().find(|(k, _)| go_identical(k, &key)) {
            Some(slot) => slot.1 = value,
            None => self.entries.push((key, value)),
        }
    }

    pub fn entries(&self) -> &[(Value, Value)] {
        &self.entries
    }

    pub fn len(&self) -> usize {
        self.entries.len()
    }

    pub fn is_empty(&self) -> bool {
        self.entries.is_empty()
    }

    /// Entries in the order Go's `fmt` package prints them.
    fn sorted(&self) -> Vec<&(Value, Value)> {
        let mut items: Vec<&(Value, Value)> = self.entries.iter().collect();
        items.sort_by(|a, b| fmt_compare(&a.0, &b.0));
        items
    }
}

/// A bound method value, such as the result of `now().Format`.
#[derive(Clone, Debug)]
pub struct BoundMethod {
    pub receiver: Value,
    pub name: &'static str,
    pub typ: Type,
}

/// A runtime value of the expression language.
#[derive(Clone, Debug)]
pub enum Value {
    Nil,
    Bool(bool),
    Int(i64),
    Int64(i64),
    Uint8(u8),
    Float(f64),
    Str(Rc<String>),
    Bytes(Rc<Vec<u8>>),
    /// `[]interface {}`
    Array(Rc<Vec<Value>>),
    /// `[]int`
    IntArray(Rc<Vec<i64>>),
    /// `[]string`
    StrArray(Rc<Vec<String>>),
    /// `[][2]interface {}`
    Pairs(Rc<Vec<(Value, Value)>>),
    /// `map[string]interface {}`
    Map(Rc<StringMap>),
    /// `map[interface {}]interface {}`
    AnyKeyMap(Rc<AnyMap>),
    /// `map[interface {}][]interface {}`
    Groups(Rc<AnyMap>),
    /// `map[int]struct {}`, produced by the optimizer for `in` over arrays
    IntSet(Rc<Vec<i64>>),
    /// `map[string]struct {}`, produced by the optimizer for `in` over arrays
    StrSet(Rc<Vec<String>>),
    Time(Rc<Time>),
    Duration(i64),
    Month(i64),
    Weekday(i64),
    /// `*time.Location`
    Location(Rc<Location>),
    /// A dereferenced `time.Location`, produced by the `OpDeref` opcode.
    DerefLocation(Rc<Location>),
    Method(Rc<BoundMethod>),
}

impl Value {
    pub fn string(s: impl Into<String>) -> Value {
        Value::Str(Rc::new(s.into()))
    }

    pub fn array(items: Vec<Value>) -> Value {
        Value::Array(Rc::new(items))
    }

    pub fn map(items: StringMap) -> Value {
        Value::Map(Rc::new(items))
    }

    /// The Go type of the value, as `reflect.TypeOf` would report it.
    pub fn go_type(&self) -> Type {
        match self {
            Value::Nil => Type::Any,
            Value::Bool(_) => Type::Bool,
            Value::Int(_) => Type::Int,
            Value::Int64(_) => Type::Int64,
            Value::Uint8(_) => Type::Uint8,
            Value::Float(_) => Type::Float64,
            Value::Str(_) => Type::Str,
            Value::Bytes(_) => Type::byte_slice(),
            Value::Array(_) => Type::any_slice(),
            Value::IntArray(_) => Type::slice_of(Type::Int),
            Value::StrArray(_) => Type::slice_of(Type::Str),
            Value::Pairs(_) => Type::slice_of(Type::Arr(2, std::sync::Arc::new(Type::Any))),
            Value::Map(_) => Type::string_any_map(),
            Value::AnyKeyMap(_) => Type::map_of(Type::Any, Type::Any),
            Value::Groups(_) => Type::map_of(Type::Any, Type::any_slice()),
            Value::IntSet(_) => Type::map_of(Type::Int, Type::EmptyStruct),
            Value::StrSet(_) => Type::map_of(Type::Str, Type::EmptyStruct),
            Value::Time(_) => Type::Time,
            Value::Duration(_) => Type::Duration,
            Value::Month(_) => Type::Month,
            Value::Weekday(_) => Type::Weekday,
            Value::Location(_) => Type::ptr_to(Type::Location),
            Value::DerefLocation(_) => Type::Location,
            Value::Method(m) => m.typ.clone(),
        }
    }

    /// What `fmt`'s `%T` prints for the value.
    pub fn type_name(&self) -> String {
        match self {
            Value::Nil => "<nil>".to_string(),
            other => other.go_type().to_string(),
        }
    }

    /// What `fmt`'s `%v` prints for the value.
    pub fn format(&self) -> String {
        let mut out = String::new();
        self.write_fmt_v(&mut out);
        out
    }

    fn write_fmt_v(&self, out: &mut String) {
        match self {
            Value::Nil => out.push_str("<nil>"),
            Value::Bool(b) => out.push_str(if *b { "true" } else { "false" }),
            Value::Int(i) | Value::Int64(i) => {
                let _ = write!(out, "{i}");
            }
            Value::Uint8(b) => {
                let _ = write!(out, "{b}");
            }
            Value::Float(f) => out.push_str(&format_float(*f)),
            Value::Str(s) => out.push_str(s),
            Value::Bytes(b) => {
                out.push('[');
                for (i, byte) in b.iter().enumerate() {
                    if i > 0 {
                        out.push(' ');
                    }
                    let _ = write!(out, "{byte}");
                }
                out.push(']');
            }
            Value::Array(items) => write_list(out, items.iter(), |out, v| v.write_fmt_v(out)),
            Value::IntArray(items) => write_list(out, items.iter(), |out, v| {
                let _ = write!(out, "{v}");
            }),
            Value::StrArray(items) => write_list(out, items.iter(), |out, v| out.push_str(v)),
            Value::Pairs(items) => write_list(out, items.iter(), |out, pair| {
                out.push('[');
                pair.0.write_fmt_v(out);
                out.push(' ');
                pair.1.write_fmt_v(out);
                out.push(']');
            }),
            Value::Map(m) => {
                out.push_str("map[");
                for (i, (k, v)) in m.iter().enumerate() {
                    if i > 0 {
                        out.push(' ');
                    }
                    out.push_str(k);
                    out.push(':');
                    v.write_fmt_v(out);
                }
                out.push(']');
            }
            Value::AnyKeyMap(m) | Value::Groups(m) => {
                out.push_str("map[");
                for (i, (k, v)) in m.sorted().into_iter().enumerate() {
                    if i > 0 {
                        out.push(' ');
                    }
                    k.write_fmt_v(out);
                    out.push(':');
                    v.write_fmt_v(out);
                }
                out.push(']');
            }
            Value::IntSet(keys) => {
                let mut sorted: Vec<i64> = keys.clone().to_vec();
                sorted.sort_unstable();
                out.push_str("map[");
                for (i, k) in sorted.iter().enumerate() {
                    if i > 0 {
                        out.push(' ');
                    }
                    let _ = write!(out, "{k}:{{}}");
                }
                out.push(']');
            }
            Value::StrSet(keys) => {
                let mut sorted: Vec<String> = keys.clone().to_vec();
                sorted.sort();
                out.push_str("map[");
                for (i, k) in sorted.iter().enumerate() {
                    if i > 0 {
                        out.push(' ');
                    }
                    let _ = write!(out, "{k}:{{}}");
                }
                out.push(']');
            }
            Value::Time(t) => out.push_str(&t.to_go_string()),
            Value::Duration(d) => out.push_str(&gotime::duration_string(*d)),
            Value::Month(m) => out.push_str(&gotime::month_name(*m)),
            Value::Weekday(d) => out.push_str(&gotime::weekday_name(*d)),
            Value::Location(l) => out.push_str(&l.to_go_string()),
            // Go prints the unexported fields of the struct.
            Value::DerefLocation(l) => out.push_str(&l.to_struct_string()),
            // Go prints function values as an address; the exact value is not
            // reproducible and is not part of the contract.
            Value::Method(_) => out.push_str("0x0"),
        }
    }

    /// `runtime.IsNil`: true for nil interfaces and nil reference kinds.
    pub fn is_nil(&self) -> bool {
        matches!(self, Value::Nil)
    }

    pub fn as_str(&self) -> Option<&str> {
        match self {
            Value::Str(s) => Some(s),
            _ => None,
        }
    }

    pub fn as_bool(&self) -> Option<bool> {
        match self {
            Value::Bool(b) => Some(*b),
            _ => None,
        }
    }

    /// The length of indexable values, or `None` when not indexable.
    pub fn length(&self) -> Option<usize> {
        match self {
            Value::Str(s) => Some(s.len()),
            Value::Bytes(b) => Some(b.len()),
            Value::Array(a) => Some(a.len()),
            Value::IntArray(a) => Some(a.len()),
            Value::StrArray(a) => Some(a.len()),
            Value::Pairs(a) => Some(a.len()),
            Value::Map(m) => Some(m.len()),
            Value::AnyKeyMap(m) | Value::Groups(m) => Some(m.len()),
            Value::IntSet(s) => Some(s.len()),
            Value::StrSet(s) => Some(s.len()),
            _ => None,
        }
    }

    /// Elements of any array-like value as `interface {}` values.
    pub fn as_slice(&self) -> Option<Vec<Value>> {
        match self {
            Value::Array(a) => Some(a.as_ref().clone()),
            Value::IntArray(a) => Some(a.iter().map(|v| Value::Int(*v)).collect()),
            Value::StrArray(a) => Some(a.iter().map(|v| Value::string(v.clone())).collect()),
            Value::Bytes(b) => Some(b.iter().map(|v| Value::Uint8(*v)).collect()),
            Value::Pairs(p) => Some(
                p.iter()
                    .map(|(k, v)| Value::array(vec![k.clone(), v.clone()]))
                    .collect(),
            ),
            _ => None,
        }
    }

    pub fn is_array(&self) -> bool {
        matches!(
            self,
            Value::Array(_)
                | Value::IntArray(_)
                | Value::StrArray(_)
                | Value::Bytes(_)
                | Value::Pairs(_)
        )
    }
}

fn write_list<'a, T: 'a, I, F>(out: &mut String, items: I, mut write: F)
where
    I: Iterator<Item = &'a T>,
    F: FnMut(&mut String, &'a T),
{
    out.push('[');
    for (i, item) in items.enumerate() {
        if i > 0 {
            out.push(' ');
        }
        write(out, item);
    }
    out.push(']');
}

/// Value equality follows `reflect.DeepEqual`, which is what the Go
/// implementation falls back to when comparing values of unknown shape.
impl PartialEq for Value {
    fn eq(&self, other: &Self) -> bool {
        deep_equal(self, other)
    }
}

/// Go's `==` on interface values: identical dynamic types and equal values.
pub fn go_identical(a: &Value, b: &Value) -> bool {
    match (a, b) {
        (Value::Nil, Value::Nil) => true,
        (Value::Bool(x), Value::Bool(y)) => x == y,
        (Value::Int(x), Value::Int(y)) => x == y,
        (Value::Int64(x), Value::Int64(y)) => x == y,
        (Value::Uint8(x), Value::Uint8(y)) => x == y,
        (Value::Float(x), Value::Float(y)) => x == y,
        (Value::Str(x), Value::Str(y)) => x == y,
        (Value::Duration(x), Value::Duration(y)) => x == y,
        (Value::Month(x), Value::Month(y)) => x == y,
        (Value::Weekday(x), Value::Weekday(y)) => x == y,
        (Value::Time(x), Value::Time(y)) => x == y,
        (Value::Location(x), Value::Location(y))
        | (Value::DerefLocation(x), Value::DerefLocation(y)) => Rc::ptr_eq(x, y) || x == y,
        _ => false,
    }
}

/// Go's `reflect.DeepEqual`, restricted to the reachable value shapes.
pub fn deep_equal(a: &Value, b: &Value) -> bool {
    if a.go_type() != b.go_type() {
        return false;
    }
    match (a, b) {
        (Value::Array(x), Value::Array(y)) => {
            x.len() == y.len() && x.iter().zip(y.iter()).all(|(p, q)| deep_equal(p, q))
        }
        (Value::IntArray(x), Value::IntArray(y)) => x == y,
        (Value::StrArray(x), Value::StrArray(y)) => x == y,
        (Value::Bytes(x), Value::Bytes(y)) => x == y,
        (Value::Pairs(x), Value::Pairs(y)) => {
            x.len() == y.len()
                && x.iter()
                    .zip(y.iter())
                    .all(|(p, q)| deep_equal(&p.0, &q.0) && deep_equal(&p.1, &q.1))
        }
        (Value::Map(x), Value::Map(y)) => {
            x.len() == y.len()
                && x.iter()
                    .all(|(k, v)| y.get(k).map(|w| deep_equal(v, w)).unwrap_or(false))
        }
        (Value::AnyKeyMap(x), Value::AnyKeyMap(y)) | (Value::Groups(x), Value::Groups(y)) => {
            x.len() == y.len()
                && x.entries()
                    .iter()
                    .all(|(k, v)| y.get(k).map(|w| deep_equal(v, w)).unwrap_or(false))
        }
        (Value::IntSet(x), Value::IntSet(y)) => {
            x.len() == y.len() && x.iter().all(|k| y.contains(k))
        }
        (Value::StrSet(x), Value::StrSet(y)) => {
            x.len() == y.len() && x.iter().all(|k| y.contains(k))
        }
        (Value::Method(_), Value::Method(_)) => false,
        _ => go_identical(a, b),
    }
}

/// The ordering `fmt` uses when printing maps: by dynamic type, then value.
fn fmt_compare(a: &Value, b: &Value) -> Ordering {
    let rank = |v: &Value| match v {
        Value::Nil => 0,
        Value::Bool(_) => 1,
        Value::Int(_) | Value::Int64(_) | Value::Uint8(_) => 2,
        Value::Float(_) => 3,
        Value::Str(_) => 4,
        _ => 5,
    };
    let (ra, rb) = (rank(a), rank(b));
    if ra != rb {
        return ra.cmp(&rb);
    }
    match (a, b) {
        (Value::Bool(x), Value::Bool(y)) => x.cmp(y),
        (Value::Int(x) | Value::Int64(x), Value::Int(y) | Value::Int64(y)) => x.cmp(y),
        (Value::Uint8(x), Value::Uint8(y)) => x.cmp(y),
        (Value::Float(x), Value::Float(y)) => x.partial_cmp(y).unwrap_or(Ordering::Equal),
        (Value::Str(x), Value::Str(y)) => x.cmp(y),
        _ => Ordering::Equal,
    }
}

// ---------------------------------------------------------------------------
// Number formatting
// ---------------------------------------------------------------------------

/// The shortest decimal digits of a finite float, with the position of the
/// decimal point, like `strconv`'s internal `decimalSlice`.
struct Digits {
    digits: Vec<u8>,
    /// The decimal point position: the value is `0.digits * 10^dp`.
    dp: i32,
    neg: bool,
}

/// Splits the scientific form Rust produces into digits and an exponent.
fn split_exponential(repr: &str) -> (bool, Vec<u8>, i32) {
    let (mantissa, exponent) = repr.split_once('e').unwrap_or((repr, "0"));
    let neg = mantissa.starts_with('-');
    let digits: Vec<u8> = mantissa.bytes().filter(|c| c.is_ascii_digit()).collect();
    (neg, digits, exponent.parse().unwrap_or(0))
}

fn shortest_digits(f: f64) -> Digits {
    // Rust's shortest form has the same number of digits as Go's, but can
    // break a tie the other way, so the digits are produced again at that
    // length, which rounds correctly.
    let (_, shortest, _) = split_exponential(&format!("{:e}", f));
    let precision = shortest.len().saturating_sub(1);
    let (neg, mut digits, exp) = split_exponential(&format!("{:.*e}", precision, f));
    while digits.len() > 1 && digits.last() == Some(&b'0') {
        digits.pop();
    }
    if digits == b"0" {
        return Digits { digits, dp: 1, neg };
    }
    Digits {
        digits,
        dp: exp + 1,
        neg,
    }
}

fn fmt_e(d: &Digits, prec: i32) -> String {
    let mut out = String::new();
    if d.neg {
        out.push('-');
    }
    out.push(*d.digits.first().unwrap_or(&b'0') as char);
    if prec > 0 {
        out.push('.');
        let nd = d.digits.len() as i32;
        let m = nd.min(prec + 1);
        let mut i = 1i32;
        while i < m {
            out.push(d.digits[i as usize] as char);
            i += 1;
        }
        while i <= prec {
            out.push('0');
            i += 1;
        }
    }
    out.push('e');
    let mut exp = d.dp - 1;
    if d.digits.is_empty() || d.digits == b"0" {
        exp = 0;
    }
    if exp < 0 {
        out.push('-');
        exp = -exp;
    } else {
        out.push('+');
    }
    if exp < 10 {
        let _ = write!(out, "0{exp}");
    } else {
        let _ = write!(out, "{exp}");
    }
    out
}

fn fmt_f(d: &Digits, prec: i32) -> String {
    let mut out = String::new();
    if d.neg {
        out.push('-');
    }
    let nd = d.digits.len() as i32;
    if d.dp > 0 {
        let m = nd.min(d.dp);
        for i in 0..m {
            out.push(d.digits[i as usize] as char);
        }
        for _ in m..d.dp {
            out.push('0');
        }
    } else {
        out.push('0');
    }
    if prec > 0 {
        out.push('.');
        for i in 0..prec {
            let j = d.dp + i;
            let ch = if j >= 0 && j < nd {
                d.digits[j as usize] as char
            } else {
                '0'
            };
            out.push(ch);
        }
    }
    out
}

/// `strconv.FormatFloat(f, 'g', -1, 64)`, which is what `%v` uses.
pub fn format_float(f: f64) -> String {
    if f.is_nan() {
        return "NaN".to_string();
    }
    if f.is_infinite() {
        return if f > 0.0 { "+Inf" } else { "-Inf" }.to_string();
    }
    let d = shortest_digits(f);
    let nd = d.digits.len() as i32;
    let exp = d.dp - 1;
    if !(-4..6).contains(&exp) {
        fmt_e(&d, nd - 1)
    } else {
        fmt_f(&d, (nd - d.dp).max(0))
    }
}

/// `strconv.FormatFloat(f, 'f', -1, 64)`.
pub fn format_float_f(f: f64) -> String {
    let d = shortest_digits(f);
    let nd = d.digits.len() as i32;
    fmt_f(&d, (nd - d.dp).max(0))
}

/// `strconv.FormatFloat(f, 'e', -1, 64)`.
pub fn format_float_e(f: f64) -> String {
    let d = shortest_digits(f);
    let nd = d.digits.len() as i32;
    fmt_e(&d, (nd - 1).max(0))
}

// ---------------------------------------------------------------------------
// Strings
// ---------------------------------------------------------------------------

/// A double-quoted Go string literal with non-printable runes escaped, like
/// the `quote` helper of the `time` package.
pub fn quote_go_string(s: &str) -> String {
    let mut out = String::with_capacity(s.len() + 2);
    out.push('"');
    for c in s.chars() {
        match c {
            '"' | '\\' => {
                out.push('\\');
                out.push(c);
            }
            c if (' '..'\u{7f}').contains(&c) => out.push(c),
            c if (c as u32) < 0x10000 => {
                let _ = write!(out, "\\u{:04x}", c as u32);
            }
            c => {
                let _ = write!(out, "\\U{:08x}", c as u32);
            }
        }
    }
    out.push('"');
    out
}

/// `strconv.Atoi`
pub fn parse_go_int(s: &str) -> Result<i64, String> {
    let trimmed = s.strip_prefix(['+', '-']).unwrap_or(s);
    if trimmed.is_empty() || !trimmed.bytes().all(|c| c.is_ascii_digit()) {
        return Err(format!(
            "strconv.Atoi: parsing {}: invalid syntax",
            quote_go_string(s)
        ));
    }
    s.parse::<i64>().map_err(|_| {
        format!(
            "strconv.Atoi: parsing {}: value out of range",
            quote_go_string(s)
        )
    })
}

/// `strconv.ParseFloat(s, 64)`, reporting the same `NumError` text.
pub fn parse_go_float(s: &str) -> Result<f64, String> {
    let syntax = || {
        format!(
            "strconv.ParseFloat: parsing {}: invalid syntax",
            quote_go_string(s)
        )
    };
    let range = || {
        format!(
            "strconv.ParseFloat: parsing {}: value out of range",
            quote_go_string(s)
        )
    };
    let lower = s.to_ascii_lowercase();
    let body = lower.strip_prefix(['+', '-']).unwrap_or(&lower);
    let sign = if lower.starts_with('-') { -1.0 } else { 1.0 };
    match body {
        "inf" | "infinity" => return Ok(sign * f64::INFINITY),
        "nan" if !lower.starts_with(['+', '-']) => return Ok(f64::NAN),
        _ => {}
    }
    if body.is_empty() || body.starts_with("0x") {
        return Err(syntax());
    }
    let value = s.parse::<f64>().map_err(|_| syntax())?;
    // Rust saturates where Go reports a range error.
    let has_nonzero_digit = body
        .split(['e', 'p'])
        .next()
        .unwrap_or("")
        .bytes()
        .any(|c| c.is_ascii_digit() && c != b'0');
    if value.is_infinite() || (value == 0.0 && has_nonzero_digit) {
        return Err(range());
    }
    Ok(value)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn floats_format_like_go() {
        let cases: &[(f64, &str)] = &[
            (0.0, "0"),
            (1.0, "1"),
            (-1.0, "-1"),
            (0.5, "0.5"),
            (1e20, "1e+20"),
            (1e21, "1e+21"),
            (1234567.0, "1.234567e+06"),
            (123456.0, "123456"),
            (0.0001, "0.0001"),
            (0.00001, "1e-05"),
            (1e-7, "1e-07"),
            (3.0, "3"),
            (2.5, "2.5"),
            (1.0 / 3.0, "0.3333333333333333"),
            (1e100, "1e+100"),
            (-1e-100, "-1e-100"),
            (1e6, "1e+06"),
            (0.1 + 0.2, "0.30000000000000004"),
            (f64::INFINITY, "+Inf"),
            (f64::NEG_INFINITY, "-Inf"),
        ];
        for (input, want) in cases {
            assert_eq!(&format_float(*input), want, "formatting {input}");
        }
        assert!(format_float(f64::NAN) == "NaN");
    }

    #[test]
    fn values_print_like_go() {
        let v = Value::array(vec![
            Value::Int(1),
            Value::string("a"),
            Value::Nil,
            Value::Bool(true),
            Value::Float(1.5),
        ]);
        assert_eq!(v.format(), "[1 a <nil> true 1.5]");
        assert_eq!(v.type_name(), "[]interface {}");

        let mut m = StringMap::new();
        m.insert("b".into(), Value::Int(2));
        m.insert("a".into(), Value::Int(1));
        m.insert("c".into(), Value::Nil);
        assert_eq!(Value::map(m).format(), "map[a:1 b:2 c:<nil>]");
    }

    #[test]
    fn quoting_matches_go() {
        assert_eq!(quote_go_string("ab"), "\"ab\"");
        assert_eq!(quote_go_string("a\"b"), "\"a\\\"b\"");
        assert_eq!(quote_go_string("a\nb"), "\"a\\u000ab\"");
    }
}
