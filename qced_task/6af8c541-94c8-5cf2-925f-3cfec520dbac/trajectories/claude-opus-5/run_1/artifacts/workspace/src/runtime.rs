//! The runtime helpers of the virtual machine, a port of `vm/runtime`.

use std::rc::Rc;

use crate::govalue::{deep_equal, AnyMap, Value};

/// A runtime failure. The Go implementation panics and the virtual machine
/// turns the panic into a located error; here the message travels as an error.
pub type RunResult<T> = Result<T, String>;

/// How a value participates in arithmetic, mirroring the type switches of the
/// generated helpers in `vm/runtime`.
#[derive(Clone, Copy, PartialEq)]
enum Num {
    Int(i64),
    Float(f64),
}

/// Classifies the builtin integer, unsigned integer and float types.
fn as_num(value: &Value) -> Option<Num> {
    match value {
        Value::Int(i) | Value::Int64(i) => Some(Num::Int(*i)),
        Value::Uint8(b) => Some(Num::Int(*b as i64)),
        Value::Float(f) => Some(Num::Float(*f)),
        _ => None,
    }
}

fn both_nums(a: &Value, b: &Value) -> Option<(Num, Num)> {
    Some((as_num(a)?, as_num(b)?))
}

/// Promotes a pair of numbers the way the generated helpers do: `float64` when
/// either side is a float, `int` otherwise.
fn promote(a: Num, b: Num) -> Result<(i64, i64), (f64, f64)> {
    match (a, b) {
        (Num::Int(x), Num::Int(y)) => Ok((x, y)),
        _ => Err((to_f64(a), to_f64(b))),
    }
}

fn to_f64(n: Num) -> f64 {
    match n {
        Num::Int(i) => i as f64,
        Num::Float(f) => f,
    }
}

fn type_of(value: &Value) -> String {
    value.type_name()
}

pub fn is_nil(value: &Value) -> bool {
    value.is_nil()
}

/// `runtime.Equal`
pub fn equal(a: &Value, b: &Value) -> bool {
    if let Some((x, y)) = both_nums(a, b) {
        return match promote(x, y) {
            Ok((x, y)) => x == y,
            Err((x, y)) => x == y,
        };
    }
    match (a, b) {
        (Value::Str(x), Value::Str(y)) => return x == y,
        (Value::Time(x), Value::Time(y)) => return x.equal(y),
        (Value::Duration(x), Value::Duration(y)) => return x == y,
        (Value::Bool(x), Value::Bool(y)) => return x == y,
        _ => {}
    }
    // Arrays compare element by element when either side is []interface {}.
    let comparable_array = |v: &Value| {
        matches!(
            v,
            Value::Array(_) | Value::IntArray(_) | Value::StrArray(_) | Value::Bytes(_)
        )
    };
    if comparable_array(a) && comparable_array(b) {
        let any_side = matches!(a, Value::Array(_)) || matches!(b, Value::Array(_));
        let same_type = a.go_type() == b.go_type();
        if any_side || same_type {
            let (Some(xs), Some(ys)) = (a.as_slice(), b.as_slice()) else {
                return false;
            };
            if xs.len() != ys.len() {
                return false;
            }
            return xs.iter().zip(ys.iter()).all(|(x, y)| equal(x, y));
        }
        return false;
    }
    if is_nil(a) && is_nil(b) {
        return true;
    }
    deep_equal(a, b)
}

macro_rules! ordering_op {
    ($name:ident, $op:tt, $symbol:literal) => {
        /// One of the ordering helpers of `vm/runtime`.
        pub fn $name(a: &Value, b: &Value) -> RunResult<bool> {
            if let Some((x, y)) = both_nums(a, b) {
                return Ok(match promote(x, y) {
                    Ok((x, y)) => x $op y,
                    Err((x, y)) => x $op y,
                });
            }
            match (a, b) {
                (Value::Str(x), Value::Str(y)) => return Ok(x.as_str() $op y.as_str()),
                (Value::Duration(x), Value::Duration(y)) => return Ok(x $op y),
                _ => {}
            }
            if let (Value::Time(x), Value::Time(y)) = (a, b) {
                let ordering = x.cmp_instant(y);
                return Ok(ordering_matches(ordering, $symbol));
            }
            Err(format!(
                "invalid operation: {} {} {}",
                type_of(a),
                $symbol,
                type_of(b)
            ))
        }
    };
}

ordering_op!(less, <, "<");
ordering_op!(more, >, ">");
ordering_op!(less_or_equal, <=, "<=");
ordering_op!(more_or_equal, >=, ">=");

fn ordering_matches(ordering: std::cmp::Ordering, symbol: &str) -> bool {
    use std::cmp::Ordering::*;
    match symbol {
        "<" => ordering == Less,
        ">" => ordering == Greater,
        "<=" => ordering != Greater,
        _ => ordering != Less,
    }
}

/// `runtime.Add`
pub fn add(a: &Value, b: &Value) -> RunResult<Value> {
    if let Some((x, y)) = both_nums(a, b) {
        return Ok(match promote(x, y) {
            Ok((x, y)) => Value::Int(x.wrapping_add(y)),
            Err((x, y)) => Value::Float(x + y),
        });
    }
    match (a, b) {
        (Value::Str(x), Value::Str(y)) => Ok(Value::string(format!("{x}{y}"))),
        (Value::Time(x), Value::Duration(y)) => Ok(Value::Time(Rc::new(x.add(*y)))),
        (Value::Duration(x), Value::Time(y)) => Ok(Value::Time(Rc::new(y.add(*x)))),
        (Value::Duration(x), Value::Duration(y)) => Ok(Value::Duration(x.wrapping_add(*y))),
        _ => Err(format!(
            "invalid operation: {} + {}",
            type_of(a),
            type_of(b)
        )),
    }
}

/// `runtime.Subtract`
pub fn subtract(a: &Value, b: &Value) -> RunResult<Value> {
    if let Some((x, y)) = both_nums(a, b) {
        return Ok(match promote(x, y) {
            Ok((x, y)) => Value::Int(x.wrapping_sub(y)),
            Err((x, y)) => Value::Float(x - y),
        });
    }
    match (a, b) {
        (Value::Time(x), Value::Time(y)) => Ok(Value::Duration(x.sub(y))),
        (Value::Time(x), Value::Duration(y)) => Ok(Value::Time(Rc::new(x.add(-*y)))),
        (Value::Duration(x), Value::Duration(y)) => Ok(Value::Duration(x.wrapping_sub(*y))),
        _ => Err(format!(
            "invalid operation: {} - {}",
            type_of(a),
            type_of(b)
        )),
    }
}

/// `runtime.Multiply`, whose type switch also covers `time.Duration`.
pub fn multiply(a: &Value, b: &Value) -> RunResult<Value> {
    let as_mul = |v: &Value| match v {
        Value::Duration(d) => Some((Num::Int(*d), true)),
        other => as_num(other).map(|n| (n, false)),
    };
    if let (Some((x, x_dur)), Some((y, y_dur))) = (as_mul(a), as_mul(b)) {
        let is_float = matches!(x, Num::Float(_)) || matches!(y, Num::Float(_));
        if is_float {
            return Ok(Value::Float(to_f64(x) * to_f64(y)));
        }
        let (x, y) = match (x, y) {
            (Num::Int(x), Num::Int(y)) => (x, y),
            _ => unreachable!("floats are handled above"),
        };
        let product = x.wrapping_mul(y);
        return Ok(if x_dur || y_dur {
            Value::Duration(product)
        } else {
            Value::Int(product)
        });
    }
    Err(format!(
        "invalid operation: {} * {}",
        type_of(a),
        type_of(b)
    ))
}

/// `runtime.Divide`
pub fn divide(a: &Value, b: &Value) -> RunResult<f64> {
    match both_nums(a, b) {
        Some((x, y)) => Ok(to_f64(x) / to_f64(y)),
        None => Err(format!(
            "invalid operation: {} / {}",
            type_of(a),
            type_of(b)
        )),
    }
}

/// `runtime.Modulo`
pub fn modulo(a: &Value, b: &Value) -> RunResult<i64> {
    let as_int = |v: &Value| match v {
        Value::Int(i) | Value::Int64(i) => Some(*i),
        Value::Uint8(b) => Some(*b as i64),
        _ => None,
    };
    match (as_int(a), as_int(b)) {
        (Some(_), Some(0)) => Err("runtime error: integer divide by zero".to_string()),
        (Some(x), Some(y)) => Ok(x.wrapping_rem(y)),
        _ => Err(format!(
            "invalid operation: {} % {}",
            type_of(a),
            type_of(b)
        )),
    }
}

/// `runtime.Exponent`
pub fn exponent(a: &Value, b: &Value) -> RunResult<f64> {
    Ok(crate::gomath::pow(to_float64(a)?, to_float64(b)?))
}

/// `runtime.Negate`
pub fn negate(value: &Value) -> RunResult<Value> {
    match value {
        Value::Float(f) => Ok(Value::Float(-f)),
        Value::Int(i) => Ok(Value::Int(i.wrapping_neg())),
        Value::Int64(i) => Ok(Value::Int64(i.wrapping_neg())),
        Value::Uint8(b) => Ok(Value::Uint8(b.wrapping_neg())),
        other => Err(format!("invalid operation: - {}", type_of(other))),
    }
}

/// `runtime.MakeRange`
pub fn make_range(min: i64, max: i64) -> Vec<i64> {
    if max < min {
        return Vec::new();
    }
    (min..=max).collect()
}

/// `runtime.ToInt`
pub fn to_int(value: &Value) -> RunResult<i64> {
    match value {
        Value::Float(f) => Ok(go_float_to_int(*f)),
        Value::Int(i) | Value::Int64(i) => Ok(*i),
        Value::Uint8(b) => Ok(*b as i64),
        other => Err(format!("invalid operation: int({})", type_of(other))),
    }
}

/// `runtime.ToInt64`
pub fn to_int64(value: &Value) -> RunResult<i64> {
    match value {
        Value::Float(f) => Ok(go_float_to_int(*f)),
        Value::Int(i) | Value::Int64(i) => Ok(*i),
        Value::Uint8(b) => Ok(*b as i64),
        other => Err(format!("invalid operation: int64({})", type_of(other))),
    }
}

/// `runtime.ToFloat64`
pub fn to_float64(value: &Value) -> RunResult<f64> {
    match value {
        Value::Float(f) => Ok(*f),
        Value::Int(i) | Value::Int64(i) => Ok(*i as f64),
        Value::Uint8(b) => Ok(*b as f64),
        other => Err(format!("invalid operation: float({})", type_of(other))),
    }
}

/// `runtime.ToBool`
pub fn to_bool(value: &Value) -> RunResult<bool> {
    match value {
        Value::Nil => Ok(false),
        Value::Bool(b) => Ok(*b),
        other => Err(format!("invalid operation: bool({})", type_of(other))),
    }
}

/// Go's conversion of a float to an int, which truncates toward zero and is
/// undefined on overflow. Go on amd64/arm64 saturates.
pub fn go_float_to_int(f: f64) -> i64 {
    if f.is_nan() {
        return 0;
    }
    if f >= i64::MAX as f64 {
        return i64::MAX;
    }
    if f <= i64::MIN as f64 {
        return i64::MIN;
    }
    f as i64
}

/// `runtime.Len`, which counts bytes for strings.
pub fn len_of(value: &Value) -> RunResult<i64> {
    match value.length() {
        Some(n) => Ok(n as i64),
        None => Err(format!(
            "invalid argument for len (type {})",
            type_of(value)
        )),
    }
}

/// `runtime.Fetch`
pub fn fetch(from: &Value, index: &Value) -> RunResult<Value> {
    if matches!(from, Value::Nil) {
        return Err(format!(
            "cannot fetch {} from {}",
            index.format(),
            type_of(from)
        ));
    }
    // Methods can be defined on any type.
    if let Some(name) = index.as_str() {
        if let Some(method) = crate::methods::bind(from, name) {
            return Ok(method);
        }
    }
    if let Some(items) = from.as_slice() {
        let i = to_int(index)?;
        let l = items.len() as i64;
        let i = if i < 0 { l + i } else { i };
        if i < 0 || i >= l {
            return Err(format!("index out of range: {i} (array length is {l})"));
        }
        return Ok(items[i as usize].clone());
    }
    match from {
        Value::Str(s) => {
            let bytes = s.as_bytes();
            let i = to_int(index)?;
            let l = bytes.len() as i64;
            let i = if i < 0 { l + i } else { i };
            if i < 0 || i >= l {
                return Err(format!("index out of range: {i} (array length is {l})"));
            }
            Ok(Value::Uint8(bytes[i as usize]))
        }
        Value::Map(m) => {
            let key = string_key(index, "reflect.Value.MapIndex")?;
            Ok(m.get(&key).cloned().unwrap_or(Value::Nil))
        }
        Value::AnyKeyMap(m) => Ok(m.get(index).cloned().unwrap_or(Value::Nil)),
        Value::Groups(m) => Ok(m
            .get(index)
            .cloned()
            .unwrap_or_else(|| Value::array(Vec::new()))),
        _ => Err(format!(
            "cannot fetch {} from {}",
            index.format(),
            type_of(from)
        )),
    }
}

/// The key of a `map[string]interface {}` lookup. Go panics inside `reflect`
/// when the key has another type.
fn string_key(key: &Value, context: &str) -> RunResult<String> {
    match key {
        Value::Str(s) => Ok(s.as_ref().clone()),
        // A nil interface becomes the zero value of the key type.
        Value::Nil => Ok(String::new()),
        other => Err(format!(
            "{context}: value of type {} is not assignable to type string",
            type_of(other)
        )),
    }
}

/// `runtime.Slice`
pub fn slice(array: &Value, from: &Value, to: &Value) -> RunResult<Value> {
    let a = to_int(from)?;
    let b = to_int(to)?;
    let clamp = |length: i64| {
        let mut a = if a < 0 { length + a } else { a };
        if a < 0 {
            a = 0;
        }
        let mut b = if b < 0 { length + b } else { b };
        if b < 0 {
            b = 0;
        }
        if b > length {
            b = length;
        }
        if a > b {
            a = b;
        }
        (a as usize, b as usize)
    };
    match array {
        Value::Str(s) => {
            let (lo, hi) = clamp(s.len() as i64);
            Ok(Value::string(
                String::from_utf8_lossy(&s.as_bytes()[lo..hi]).into_owned(),
            ))
        }
        Value::Array(items) => {
            let (lo, hi) = clamp(items.len() as i64);
            Ok(Value::array(items[lo..hi].to_vec()))
        }
        Value::IntArray(items) => {
            let (lo, hi) = clamp(items.len() as i64);
            Ok(Value::IntArray(Rc::new(items[lo..hi].to_vec())))
        }
        Value::StrArray(items) => {
            let (lo, hi) = clamp(items.len() as i64);
            Ok(Value::StrArray(Rc::new(items[lo..hi].to_vec())))
        }
        Value::Bytes(items) => {
            let (lo, hi) = clamp(items.len() as i64);
            Ok(Value::Bytes(Rc::new(items[lo..hi].to_vec())))
        }
        Value::Pairs(items) => {
            let (lo, hi) = clamp(items.len() as i64);
            Ok(Value::Pairs(Rc::new(items[lo..hi].to_vec())))
        }
        other => Err(format!("cannot slice {}", other.format())),
    }
}

/// `runtime.In`
pub fn contains_key(needle: &Value, array: &Value) -> RunResult<bool> {
    if matches!(array, Value::Nil) {
        return Ok(false);
    }
    if let Some(items) = array.as_slice() {
        return Ok(items.iter().any(|item| equal(item, needle)));
    }
    match array {
        Value::Map(m) => {
            let key = string_key(needle, "reflect.Value.MapIndex")?;
            Ok(m.contains_key(&key))
        }
        Value::AnyKeyMap(m) | Value::Groups(m) => Ok(m.get(needle).is_some()),
        Value::IntSet(keys) => match needle {
            Value::Int(i) => Ok(keys.contains(i)),
            _ => Ok(false),
        },
        Value::StrSet(keys) => match needle {
            Value::Str(s) => Ok(keys.contains(s.as_ref())),
            _ => Ok(false),
        },
        // Structs look up a field by name; the structs reachable here have no
        // exported fields.
        Value::Time(_) | Value::Location(_) => match needle {
            Value::Str(_) => Ok(false),
            other => Err(format!(
                "cannot use {} as field name of {}",
                type_of(other),
                type_of(array)
            )),
        },
        other => Err(format!("operator \"in\" not defined on {}", type_of(other))),
    }
}

/// Sorts an array like `sort.Sort` over `runtime.Sort`, which uses `Less`.
pub fn sort_values(values: &mut Vec<Value>, desc: bool) -> RunResult<()> {
    let mut err = None;
    merge_sort(values, &mut |a, b| {
        let result = if desc { less(b, a) } else { less(a, b) };
        match result {
            Ok(v) => v,
            Err(message) => {
                if err.is_none() {
                    err = Some(message);
                }
                false
            }
        }
    });
    match err {
        Some(message) => Err(message),
        None => Ok(()),
    }
}

/// Sorts `array` by the matching entries of `keys`, like `runtime.SortBy`.
pub fn sort_by(array: &mut Vec<Value>, keys: &mut Vec<Value>, desc: bool) -> RunResult<()> {
    let mut indices: Vec<usize> = (0..array.len()).collect();
    let mut err = None;
    merge_sort(&mut indices, &mut |i, j| {
        let result = if desc {
            less(&keys[*j], &keys[*i])
        } else {
            less(&keys[*i], &keys[*j])
        };
        match result {
            Ok(v) => v,
            Err(message) => {
                if err.is_none() {
                    err = Some(message);
                }
                false
            }
        }
    });
    if let Some(message) = err {
        return Err(message);
    }
    let sorted_array: Vec<Value> = indices.iter().map(|i| array[*i].clone()).collect();
    let sorted_keys: Vec<Value> = indices.iter().map(|i| keys[*i].clone()).collect();
    *array = sorted_array;
    *keys = sorted_keys;
    Ok(())
}

/// A stable merge sort, used so a failing comparison cannot panic.
fn merge_sort<T: Clone>(items: &mut Vec<T>, less: &mut impl FnMut(&T, &T) -> bool) {
    let n = items.len();
    if n < 2 {
        return;
    }
    let mut right = items.split_off(n / 2);
    merge_sort(items, less);
    merge_sort(&mut right, less);
    let left = std::mem::take(items);
    let mut merged = Vec::with_capacity(n);
    let mut i = 0;
    let mut j = 0;
    while i < left.len() && j < right.len() {
        if less(&right[j], &left[i]) {
            merged.push(right[j].clone());
            j += 1;
        } else {
            merged.push(left[i].clone());
            i += 1;
        }
    }
    merged.extend_from_slice(&left[i..]);
    merged.extend_from_slice(&right[j..]);
    *items = merged;
}

/// Appends a value to the group of `key`, like the `OpGroupBy` opcode.
pub fn group_by(groups: &mut AnyMap, key: Value, item: Value) {
    let mut existing = match groups.get(&key) {
        Some(Value::Array(items)) => items.as_ref().clone(),
        _ => Vec::new(),
    };
    existing.push(item);
    groups.insert(key, Value::array(existing));
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn arithmetic_promotes_like_go() {
        assert!(matches!(
            add(&Value::Int(1), &Value::Int(2)),
            Ok(Value::Int(3))
        ));
        assert!(matches!(
            add(&Value::Int(1), &Value::Float(2.0)),
            Ok(Value::Float(f)) if f == 3.0
        ));
        assert!(matches!(
            multiply(&Value::Int(2), &Value::Duration(3)),
            Ok(Value::Duration(6))
        ));
        assert_eq!(divide(&Value::Int(1), &Value::Int(2)), Ok(0.5));
        assert_eq!(modulo(&Value::Int(7), &Value::Int(3)), Ok(1));
        assert_eq!(
            modulo(&Value::Int(1), &Value::Int(0)),
            Err("runtime error: integer divide by zero".to_string())
        );
    }

    #[test]
    fn mismatched_operands_report_go_types() {
        assert_eq!(
            add(&Value::Int(1), &Value::string("a")),
            Err("invalid operation: int + string".to_string())
        );
        assert_eq!(
            less(&Value::Nil, &Value::Int(1)),
            Err("invalid operation: <nil> < int".to_string())
        );
    }

    #[test]
    fn equality_compares_arrays_elementwise() {
        let a = Value::array(vec![Value::Int(1), Value::Int(2)]);
        let b = Value::IntArray(Rc::new(vec![1, 2]));
        assert!(equal(&a, &b));
        assert!(!equal(&a, &Value::array(vec![Value::Int(1)])));
    }
}
