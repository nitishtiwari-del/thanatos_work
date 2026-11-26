/*
Copyright 2017 Google Inc. All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

//! The functions and operators of the Jsonnet standard library that are
//! implemented natively.

mod manifest;

use std::cmp::Ordering;
use std::collections::HashMap;
use std::rc::Rc;

use base64::Engine;
use md5::Md5;
use sha1::Sha1;
use sha2::{Digest, Sha256, Sha512};
use sha3::Sha3_512;

use crate::ast::{BinaryOp, Expr, Identifier, LiteralNull, MakeArrayElement, NodeBase, UnaryOp};
use crate::errors::{Error, RuntimeError};
use crate::gofmt;
use crate::gomath;
use crate::interpreter::{unparse_string, Interpreter, Json};
use crate::value::*;
use crate::yaml;

use manifest::{builtin_manifest_json_ex, builtin_manifest_toml_ex, builtin_manifest_yaml_doc};

// Arithmetic and comparison operators
// -------------------------------------

pub fn builtin_plus(i: &mut Interpreter, x: Value, y: Value) -> EvalResult<Value> {
    if let Value::Str(right) = &y {
        let left = builtin_to_string(i, x)?;
        let left = i.get_string(&left)?;
        return Ok(Value::Str(JStr::concat(&left, right)));
    }
    match &x {
        Value::Number(left) => {
            let right = i.get_number(&y)?;
            make_double_check(i, left + right)
        }
        Value::Str(left) => {
            let right = builtin_to_string(i, y)?;
            let right = i.get_string(&right)?;
            Ok(Value::Str(JStr::concat(left, &right)))
        }
        Value::Object(left) => match &y {
            Value::Object(right) => Ok(Value::Object(ObjectValue::extended(left, right))),
            _ => Err(i.type_error_specific(&y, ValueType::Object)),
        },
        Value::Array(left) => {
            let right = i.get_array(&y)?;
            Ok(Value::Array(ArrayValue::concat(left, &right)))
        }
        _ => Err(i.type_error_general(&x)),
    }
}

fn builtin_minus(i: &mut Interpreter, xv: Value, yv: Value) -> EvalResult<Value> {
    let x = i.get_number(&xv)?;
    let y = i.get_number(&yv)?;
    make_double_check(i, x - y)
}

fn builtin_mult(i: &mut Interpreter, xv: Value, yv: Value) -> EvalResult<Value> {
    let x = i.get_number(&xv)?;
    let y = i.get_number(&yv)?;
    make_double_check(i, x * y)
}

fn builtin_div(i: &mut Interpreter, xv: Value, yv: Value) -> EvalResult<Value> {
    let x = i.get_number(&xv)?;
    let y = i.get_number(&yv)?;
    if y == 0.0 {
        return Err(i.error("Division by zero."));
    }
    make_double_check(i, x / y)
}

fn builtin_modulo(i: &mut Interpreter, xv: Value, yv: Value) -> EvalResult<Value> {
    let x = i.get_number(&xv)?;
    let y = i.get_number(&yv)?;
    if y == 0.0 {
        return Err(i.error("Division by zero."));
    }
    make_double_check(i, x % y)
}

fn value_cmp(i: &mut Interpreter, x: &Value, y: &Value) -> EvalResult<Ordering> {
    match x {
        Value::Number(left) => {
            let right = i.get_number(y)?;
            Ok(float_cmp(*left, right))
        }
        Value::Str(left) => {
            let right = i.get_string(y)?;
            Ok(JStr::cmp(left, &right))
        }
        Value::Array(left) => {
            let right = i.get_array(y)?;
            array_cmp(i, left, &right)
        }
        _ => Err(i.type_error_general(x)),
    }
}

fn float_cmp(a: f64, b: f64) -> Ordering {
    if a < b {
        Ordering::Less
    } else if a > b {
        Ordering::Greater
    } else {
        Ordering::Equal
    }
}

fn array_cmp(i: &mut Interpreter, x: &ArrayRef, y: &ArrayRef) -> EvalResult<Ordering> {
    let shorter = std::cmp::min(x.len(), y.len());
    for index in 0..shorter {
        let left = x.clone().index(i, index as i64)?;
        let right = y.clone().index(i, index as i64)?;
        let cmp = value_cmp(i, &left, &right)?;
        if cmp != Ordering::Equal {
            return Ok(cmp);
        }
    }
    Ok(x.len().cmp(&y.len()))
}

fn builtin_less(i: &mut Interpreter, x: Value, y: Value) -> EvalResult<Value> {
    let r = value_cmp(i, &x, &y)?;
    Ok(Value::Boolean(r == Ordering::Less))
}

fn builtin_greater(i: &mut Interpreter, x: Value, y: Value) -> EvalResult<Value> {
    let r = value_cmp(i, &x, &y)?;
    Ok(Value::Boolean(r == Ordering::Greater))
}

fn builtin_greater_eq(i: &mut Interpreter, x: Value, y: Value) -> EvalResult<Value> {
    let r = value_cmp(i, &x, &y)?;
    Ok(Value::Boolean(r != Ordering::Less))
}

fn builtin_less_eq(i: &mut Interpreter, x: Value, y: Value) -> EvalResult<Value> {
    let r = value_cmp(i, &x, &y)?;
    Ok(Value::Boolean(r != Ordering::Greater))
}

fn builtin_length(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    let num = match &x {
        Value::Object(obj) => object_fields(obj, Hidden::Without).len(),
        Value::Array(array) => array.len(),
        Value::Str(s) => s.len(),
        Value::Func(function) => function
            .parameters()
            .iter()
            .filter(|param| param.default_arg.is_none())
            .count(),
        _ => return Err(i.type_error_general(&x)),
    };
    Ok(Value::Number(num as f64))
}

pub fn value_to_string(i: &mut Interpreter, x: Value) -> EvalResult<String> {
    if let Value::Str(s) = &x {
        return Ok(s.to_string_value());
    }

    let mut buf = String::new();
    i.manifest_and_serialize_json(&mut buf, &x, false, "")?;
    Ok(buf)
}

pub fn builtin_to_string(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    let s = value_to_string(i, x)?;
    Ok(Value::str(&s))
}

fn builtin_trace(i: &mut Interpreter, x: Value, y: Value) -> EvalResult<Value> {
    let x_str = i.get_string(&x)?;
    let trace = i.current_trace().clone();
    let loc = trace.loc.unwrap_or_default();
    let filename = loc
        .file
        .as_ref()
        .map_or(String::new(), |file| file.diagnostic_file_name.clone());
    let line = loc.begin.line;
    let message = format!("TRACE: {}:{} {}\n", filename, line, x_str.to_string_value());
    i.write_trace(&message);
    Ok(y)
}

fn builtin_make_array(i: &mut Interpreter, szv: Value, funcv: Value) -> EvalResult<Value> {
    let sz = i.get_int(&szv)?;
    let fun = i.get_function(&funcv)?;
    let mut elems = Vec::new();
    for index in 0..sz {
        let elem = CachedThunk::new(
            Environment::default().shared(),
            Rc::new(Expr::MakeArrayElement(MakeArrayElement {
                base: NodeBase::default(),
                function: fun.clone(),
                index: index as usize,
            })),
        );
        elems.push(elem);
    }
    Ok(Value::Array(ArrayValue::new(elems)))
}

fn builtin_flat_map(i: &mut Interpreter, funcv: Value, arrv: Value) -> EvalResult<Value> {
    let fun = i.get_function(&funcv)?;
    match &arrv {
        Value::Array(array) => {
            let num = array.len();
            // Start with the capacity of the original array.  This may spare
            // us a few reallocations.
            let mut elems = Vec::with_capacity(num);
            for counter in 0..num {
                let returned_value = i.call_function(
                    &fun,
                    CallArguments::positional(vec![array.elements[counter].clone()]),
                )?;
                let returned = i.get_array(&returned_value)?;
                elems.extend(returned.elements.iter().cloned());
            }
            Ok(Value::Array(ArrayValue::new(elems)))
        }
        Value::Str(s) => {
            let mut str_buf = String::new();
            for elem in s.runes().iter() {
                let returned_value = i.call_function(
                    &fun,
                    CallArguments::positional(vec![CachedThunk::ready(Value::from_runes(vec![
                        *elem,
                    ]))]),
                )?;
                let returned = i.get_string(&returned_value)?;
                str_buf.push_str(&returned.to_string_value());
            }
            Ok(Value::str(&str_buf))
        }
        _ => Err(i.error(format!(
            "std.flatMap second param must be array / string, got {}",
            arrv.type_name()
        ))),
    }
}

/// Like `builtin_flat_map`, but only accepts an array as the second value.
/// Desugared comprehensions contain a call to this function, rather than
/// `builtin_flat_map`, so that a better error message is printed when the
/// comprehension would iterate over a non-array.
fn builtin_flat_map_array(i: &mut Interpreter, funcv: Value, arrv: Value) -> EvalResult<Value> {
    match &arrv {
        Value::Array(_) => builtin_flat_map(i, funcv, arrv),
        _ => Err(i.type_error_specific(&arrv, ValueType::Array)),
    }
}

fn join_arrays(i: &mut Interpreter, sep: &ArrayRef, arr: &ArrayRef) -> EvalResult<Value> {
    let mut result = Vec::with_capacity(arr.len());
    let mut first = true;
    for elem in arr.elements.iter() {
        let elem_value = elem.get_value(i)?;
        match &elem_value {
            Value::Null => continue,
            Value::Array(v) => {
                if !first {
                    result.extend(sep.elements.iter().cloned());
                }
                result.extend(v.elements.iter().cloned());
            }
            _ => return Err(i.type_error_specific(&elem_value, ValueType::Array)),
        }
        first = false;
    }
    Ok(Value::Array(ArrayValue::new(result)))
}

fn join_strings(i: &mut Interpreter, sep: &StrRef, arr: &ArrayRef) -> EvalResult<Value> {
    let mut result: Vec<char> = Vec::with_capacity(arr.len());
    let mut first = true;
    for elem in arr.elements.iter() {
        let elem_value = elem.get_value(i)?;
        match &elem_value {
            Value::Null => continue,
            Value::Str(v) => {
                if !first {
                    result.extend(sep.runes().iter());
                }
                result.extend(v.runes().iter());
            }
            _ => return Err(i.type_error_specific(&elem_value, ValueType::String)),
        }
        first = false;
    }
    Ok(Value::from_runes(result))
}

fn builtin_join(i: &mut Interpreter, sep: Value, arrv: Value) -> EvalResult<Value> {
    let arr = i.get_array(&arrv)?;
    match &sep {
        Value::Str(sep) => join_strings(i, sep, &arr),
        Value::Array(sep) => join_arrays(i, sep, &arr),
        _ => Err(i.error(format!(
            "join first parameter should be string or array, got {}",
            sep.type_name()
        ))),
    }
}

/// The elements of a value that can be folded over.
fn fold_elements(i: &Interpreter, arrv: &Value, name: &str) -> EvalResult<Vec<ThunkRef>> {
    match arrv {
        Value::Str(s) => Ok(s
            .runes()
            .iter()
            .map(|item| CachedThunk::ready(Value::from_runes(vec![*item])))
            .collect()),
        Value::Array(array) => Ok(array.elements.clone()),
        _ => Err(i.error(format!(
            "{} second parameter should be string or array, got {}",
            name,
            arrv.type_name()
        ))),
    }
}

fn builtin_foldl(
    i: &mut Interpreter,
    funcv: Value,
    arrv: Value,
    initv: Value,
) -> EvalResult<Value> {
    let fun = i.get_function(&funcv)?;
    let elements = fold_elements(i, &arrv, "foldl")?;

    let mut acc_value = initv;
    for element in elements {
        acc_value = i.call_function(
            &fun,
            CallArguments::positional(vec![CachedThunk::ready(acc_value), element]),
        )?;
    }

    Ok(acc_value)
}

fn builtin_foldr(
    i: &mut Interpreter,
    funcv: Value,
    arrv: Value,
    initv: Value,
) -> EvalResult<Value> {
    let fun = i.get_function(&funcv)?;
    let elements = fold_elements(i, &arrv, "foldr")?;

    let mut acc_value = initv;
    for element in elements.into_iter().rev() {
        acc_value = i.call_function(
            &fun,
            CallArguments::positional(vec![element, CachedThunk::ready(acc_value)]),
        )?;
    }

    Ok(acc_value)
}

fn builtin_reverse(i: &mut Interpreter, arrv: Value) -> EvalResult<Value> {
    let arr = i.get_array(&arrv)?;
    let reversed: Vec<ThunkRef> = arr.elements.iter().rev().cloned().collect();
    Ok(Value::Array(ArrayValue::new(reversed)))
}

fn builtin_filter(i: &mut Interpreter, funcv: Value, arrv: Value) -> EvalResult<Value> {
    let arr = i.get_array(&arrv)?;
    let fun = i.get_function(&funcv)?;
    let num = arr.len();
    let mut elems = Vec::with_capacity(num);
    for counter in 0..num {
        let included_value = i.call_function(
            &fun,
            CallArguments::positional(vec![arr.elements[counter].clone()]),
        )?;
        let included = i.get_boolean(&included_value)?;
        if included {
            elems.push(arr.elements[counter].clone());
        }
    }
    Ok(Value::Array(ArrayValue::new(elems)))
}

fn builtin_lstrip_chars(i: &mut Interpreter, str_val: Value, chars: Value) -> EvalResult<Value> {
    let mut current = match &str_val {
        Value::Str(s) => s.clone(),
        _ => {
            return Err(i.error(format!(
                "Unexpected type {}, expected string",
                str_val.type_name()
            )))
        }
    };
    loop {
        if current.is_empty() {
            return Ok(Value::Str(current));
        }
        let index = current.index(i, 0)?;
        if !raw_member(i, &chars, &index)? {
            return Ok(Value::Str(current));
        }
        let runes = current.runes();
        current = JStr::from_runes(runes[1..].to_vec());
    }
}

fn builtin_rstrip_chars(i: &mut Interpreter, str_val: Value, chars: Value) -> EvalResult<Value> {
    let mut current = match &str_val {
        Value::Str(s) => s.clone(),
        _ => {
            return Err(i.error(format!(
                "Unexpected type {}, expected string",
                str_val.type_name()
            )))
        }
    };
    loop {
        if current.is_empty() {
            return Ok(Value::Str(current));
        }
        let index = current.index(i, current.len() as i64 - 1)?;
        if !raw_member(i, &chars, &index)? {
            return Ok(Value::Str(current));
        }
        let runes = current.runes();
        current = JStr::from_runes(runes[..runes.len() - 1].to_vec());
    }
}

fn builtin_strip_chars(i: &mut Interpreter, str_val: Value, chars: Value) -> EvalResult<Value> {
    let lstrip_chars = builtin_lstrip_chars(i, str_val, chars.clone())?;
    builtin_rstrip_chars(i, lstrip_chars, chars)
}

fn raw_member(i: &mut Interpreter, arrv: &Value, value: &Value) -> EvalResult<bool> {
    match arrv {
        Value::Str(_) => {
            let val_string = i.get_string(value)?;
            let arr_string = i.get_string(arrv)?;
            Ok(arr_string
                .to_string_value()
                .contains(&val_string.to_string_value()))
        }
        Value::Array(array) => {
            for elem in array.elements.iter() {
                let elem_value = elem.get_value(i)?;
                if raw_equals(i, &elem_value, value)? {
                    return Ok(true);
                }
            }
            Ok(false)
        }
        _ => Err(i.error("std.member first argument must be an array or a string")),
    }
}

fn builtin_member(i: &mut Interpreter, arrv: Value, value: Value) -> EvalResult<Value> {
    let eq = raw_member(i, &arrv, &value)?;
    Ok(Value::Boolean(eq))
}

fn builtin_sort(i: &mut Interpreter, arguments: Vec<Option<Value>>) -> EvalResult<Value> {
    let arrv = arguments[0].clone().expect("sort without an array");
    let key_fv = arguments[1].clone().expect("sort without a key function");

    let arr = i.get_array(&arrv)?;
    let key_f = i.get_function(&key_fv)?;
    let num = arr.len();

    let mut keys = Vec::with_capacity(num);
    for counter in 0..num {
        keys.push(i.call_function(
            &key_f,
            CallArguments::positional(vec![arr.elements[counter].clone()]),
        )?);
    }

    let mut order: Vec<usize> = (0..num).collect();
    let mut err: Option<Error> = None;
    order.sort_by(|&a, &b| {
        if err.is_some() {
            return Ordering::Equal;
        }
        match value_cmp(i, &keys[a], &keys[b]) {
            Ok(ordering) => ordering,
            Err(error) => {
                err = Some(error);
                Ordering::Equal
            }
        }
    });
    if let Some(err) = err {
        return Err(err);
    }

    let sorted = order
        .into_iter()
        .map(|index| arr.elements[index].clone())
        .collect();
    Ok(Value::Array(ArrayValue::new(sorted)))
}

fn builtin_range(i: &mut Interpreter, fromv: Value, tov: Value) -> EvalResult<Value> {
    let from = i.get_int(&fromv)?;
    let to = i.get_int(&tov)?;
    let mut elems = Vec::new();
    if to - from + 1 > 0 {
        for index in from..=to {
            elems.push(CachedThunk::ready(Value::number_from_int(index as i64)));
        }
    }
    Ok(Value::Array(ArrayValue::new(elems)))
}

fn builtin_negation(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    let b = i.get_boolean(&x)?;
    Ok(Value::Boolean(!b))
}

fn builtin_xnor(i: &mut Interpreter, xv: Value, yv: Value) -> EvalResult<Value> {
    let p = i.get_boolean(&xv)?;
    let q = i.get_boolean(&yv)?;
    Ok(Value::Boolean(p == q))
}

fn builtin_xor(i: &mut Interpreter, xv: Value, yv: Value) -> EvalResult<Value> {
    let p = i.get_boolean(&xv)?;
    let q = i.get_boolean(&yv)?;
    Ok(Value::Boolean(p != q))
}

fn builtin_bit_neg(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    let n = i.get_number(&x)?;
    Ok(Value::number_from_int(!gomath::float_to_i64(n)))
}

fn builtin_identity(_i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    Ok(x)
}

fn builtin_unary_plus(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    let n = i.get_number(&x)?;
    Ok(Value::Number(n))
}

fn builtin_unary_minus(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    let n = i.get_number(&x)?;
    Ok(Value::Number(-n))
}

/// Since we have a builtin implementation of equals it's no longer really
/// needed and it should be deprecated eventually.
fn primitive_equals(i: &mut Interpreter, x: Value, y: Value) -> EvalResult<Value> {
    if x.value_type() != y.value_type() {
        return Ok(Value::Boolean(false));
    }
    match &x {
        Value::Boolean(left) => {
            let right = i.get_boolean(&y)?;
            Ok(Value::Boolean(*left == right))
        }
        Value::Number(left) => {
            let right = i.get_number(&y)?;
            Ok(Value::Boolean(*left == right))
        }
        Value::Str(left) => {
            let right = i.get_string(&y)?;
            Ok(Value::Boolean(JStr::equals(left, &right)))
        }
        Value::Null => Ok(Value::Boolean(true)),
        Value::Func(_) => Err(i.error("Cannot test equality of functions")),
        _ => Err(i.error(format!(
            "primitiveEquals operates on primitive types, got {}",
            x.type_name()
        ))),
    }
}

fn raw_equals(i: &mut Interpreter, x: &Value, y: &Value) -> EvalResult<bool> {
    if x.value_type() != y.value_type() {
        return Ok(false);
    }
    match x {
        Value::Boolean(left) => {
            let right = i.get_boolean(y)?;
            Ok(*left == right)
        }
        Value::Number(left) => {
            let right = i.get_number(y)?;
            Ok(*left == right)
        }
        Value::Str(left) => {
            let right = i.get_string(y)?;
            Ok(JStr::equals(left, &right))
        }
        Value::Null => Ok(true),
        Value::Array(left) => {
            let right = i.get_array(y)?;
            if left.len() != right.len() {
                return Ok(false);
            }
            for j in 0..left.len() {
                let left_elem = left.elements[j].get_value(i)?;
                let right_elem = right.elements[j].get_value(i)?;
                if !raw_equals(i, &left_elem, &right_elem)? {
                    return Ok(false);
                }
            }
            Ok(true)
        }
        Value::Object(left) => {
            let right = i.get_object(y)?;
            let left_fields = object_fields_sorted(left, Hidden::Without);
            let right_fields = object_fields_sorted(&right, Hidden::Without);
            if left_fields != right_fields {
                return Ok(false);
            }
            for field_name in left_fields.iter() {
                let left_field = object_index(i, &SelfBinding::for_object(left), field_name)?;
                let right_field = object_index(i, &SelfBinding::for_object(&right), field_name)?;
                if !raw_equals(i, &left_field, &right_field)? {
                    return Ok(false);
                }
            }
            Ok(true)
        }
        Value::Func(_) => Err(i.error("Cannot test equality of functions")),
    }
}

fn builtin_equals(i: &mut Interpreter, x: Value, y: Value) -> EvalResult<Value> {
    let eq = raw_equals(i, &x, &y)?;
    Ok(Value::Boolean(eq))
}

fn builtin_not_equals(i: &mut Interpreter, x: Value, y: Value) -> EvalResult<Value> {
    let eq = raw_equals(i, &x, &y)?;
    Ok(Value::Boolean(!eq))
}

fn builtin_type(_i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    Ok(Value::str(x.type_name()))
}

fn builtin_md5(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    let str_val = i.get_string(&x)?;
    let hash = Md5::digest(str_val.to_string_value().as_bytes());
    Ok(Value::str(&hex_encode(&hash)))
}

fn builtin_sha1(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    let str_val = i.get_string(&x)?;
    let hash = Sha1::digest(str_val.to_string_value().as_bytes());
    Ok(Value::str(&hex_encode(&hash)))
}

fn builtin_sha256(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    let str_val = i.get_string(&x)?;
    let hash = Sha256::digest(str_val.to_string_value().as_bytes());
    Ok(Value::str(&hex_encode(&hash)))
}

fn builtin_sha512(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    let str_val = i.get_string(&x)?;
    let hash = Sha512::digest(str_val.to_string_value().as_bytes());
    Ok(Value::str(&hex_encode(&hash)))
}

fn builtin_sha3(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    let str_val = i.get_string(&x)?;
    let hash = Sha3_512::digest(str_val.to_string_value().as_bytes());
    Ok(Value::str(&hex_encode(&hash)))
}

fn hex_encode(bytes: &[u8]) -> String {
    let mut out = String::with_capacity(bytes.len() * 2);
    for byte in bytes {
        out.push_str(&format!("{:02x}", byte));
    }
    out
}

fn builtin_base64(i: &mut Interpreter, input: Value) -> EvalResult<Value> {
    let sanity_check = |v: i64| -> Option<String> {
        if !(0..=255).contains(&v) {
            return Some(format!(
                "base64 encountered invalid codepoint value in the array (must be 0 <= X <= 255), got {}",
                v
            ));
        }
        None
    };

    let byte_arr: Vec<u8> = match &input {
        Value::Str(_) => {
            let v_str = i.get_string(&input)?;
            let s = v_str.to_string_value();
            for r in s.chars() {
                if let Some(msg) = sanity_check(r as i64) {
                    return Err(Error::Runtime(RuntimeError::new(
                        msg,
                        i.get_current_stack_trace(),
                    )));
                }
            }
            s.into_bytes()
        }
        Value::Array(_) => {
            let v_arr = i.get_array(&input)?;
            let mut byte_arr = Vec::with_capacity(v_arr.len());
            for thunk in v_arr.elements.iter() {
                let value = thunk.get_value(i)?;
                let v_int = match i.get_int(&value) {
                    Ok(v_int) => v_int,
                    Err(_) => {
                        let msg = format!(
                            "base64 encountered a non-integer value in the array, got {}",
                            value.type_name()
                        );
                        return Err(Error::Runtime(RuntimeError::new(
                            msg,
                            i.get_current_stack_trace(),
                        )));
                    }
                };
                if let Some(msg) = sanity_check(v_int as i64) {
                    return Err(Error::Runtime(RuntimeError::new(
                        msg,
                        i.get_current_stack_trace(),
                    )));
                }
                byte_arr.push(v_int as u8);
            }
            byte_arr
        }
        _ => {
            let msg = format!(
                "base64 can only base64 encode strings / arrays of single bytes, got {}",
                input.type_name()
            );
            return Err(Error::Runtime(RuntimeError::new(
                msg,
                i.get_current_stack_trace(),
            )));
        }
    };

    let encoded = base64::engine::general_purpose::STANDARD.encode(&byte_arr);
    Ok(Value::str(&encoded))
}

fn builtin_encode_utf8(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    let str_val = i.get_string(&x)?;
    let s = str_val.to_string_value();
    let elems = s
        .as_bytes()
        .iter()
        .map(|c| CachedThunk::ready(Value::Number(*c as f64)))
        .collect();
    Ok(Value::Array(ArrayValue::new(elems)))
}

fn builtin_decode_utf8(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    let arr = i.get_array(&x)?;
    let mut bs = Vec::with_capacity(arr.len());
    for pos in 0..arr.len() {
        let value = arr.elements[pos].get_value(i)?;
        let v = i.get_int(&value)?;
        if !(0..=255).contains(&v) {
            return Err(i.error(format!(
                "Bytes must be integers in range [0, 255], got {}",
                v
            )));
        }
        bs.push(v as u8);
    }
    Ok(Value::str(&String::from_utf8_lossy(&bs)))
}

/// Maximum allowed unicode codepoint, see
/// <https://en.wikipedia.org/wiki/Unicode#Architecture_and_terminology>
const CODEPOINT_MAX: f64 = 0x10FFFF as f64;

fn builtin_char(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    let n = i.get_number(&x)?;
    if n > CODEPOINT_MAX {
        return Err(i.error(format!(
            "Invalid unicode codepoint, got {}",
            gofmt::format_float(n)
        )));
    } else if n < 0.0 {
        return Err(i.error(format!(
            "Codepoints must be >= 0, got {}",
            gofmt::format_float(n)
        )));
    }
    // Go converts surrogate and otherwise invalid code points to the
    // replacement character.
    let c = char::from_u32(n as u32).unwrap_or('\u{fffd}');
    Ok(Value::from_runes(vec![c]))
}

fn builtin_codepoint(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    let str_val = i.get_string(&x)?;
    if str_val.len() != 1 {
        return Err(i.error(format!(
            "codepoint takes a string of length 1, got length {}",
            str_val.len()
        )));
    }
    Ok(Value::Number(str_val.runes()[0] as u32 as f64))
}

pub fn make_double_check(i: &Interpreter, x: f64) -> EvalResult<Value> {
    if x.is_nan() {
        return Err(i.error("Not a number"));
    }
    if x.is_infinite() {
        return Err(i.error("Overflow"));
    }
    Ok(Value::Number(x))
}

fn lift_numeric(i: &mut Interpreter, x: Value, f: impl Fn(f64) -> f64) -> EvalResult<Value> {
    let n = i.get_number(&x)?;
    make_double_check(i, f(n))
}

fn lift_numeric2(
    i: &mut Interpreter,
    x: Value,
    y: Value,
    f: impl Fn(f64, f64) -> f64,
) -> EvalResult<Value> {
    let nx = i.get_number(&x)?;
    let ny = i.get_number(&y)?;
    make_double_check(i, f(nx, ny))
}

fn lift_numeric_to_boolean(
    i: &mut Interpreter,
    x: Value,
    f: impl Fn(f64) -> bool,
) -> EvalResult<Value> {
    let n = i.get_number(&x)?;
    Ok(Value::Boolean(f(n)))
}

fn builtin_sqrt(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    lift_numeric(i, x, f64::sqrt)
}

fn builtin_hypot(i: &mut Interpreter, x: Value, y: Value) -> EvalResult<Value> {
    lift_numeric2(i, x, y, f64::hypot)
}

fn builtin_ceil(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    lift_numeric(i, x, f64::ceil)
}

fn builtin_floor(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    lift_numeric(i, x, f64::floor)
}

fn builtin_sin(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    lift_numeric(i, x, f64::sin)
}

fn builtin_cos(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    lift_numeric(i, x, f64::cos)
}

fn builtin_tan(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    lift_numeric(i, x, f64::tan)
}

fn builtin_asin(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    lift_numeric(i, x, f64::asin)
}

fn builtin_acos(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    lift_numeric(i, x, f64::acos)
}

fn builtin_atan(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    lift_numeric(i, x, f64::atan)
}

fn builtin_atan2(i: &mut Interpreter, y: Value, x: Value) -> EvalResult<Value> {
    lift_numeric2(i, y, x, f64::atan2)
}

fn builtin_log(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    lift_numeric(i, x, gomath::log)
}

fn builtin_exp(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    lift_numeric(i, x, |f| {
        let res = gomath::exp(f);
        if res == 0.0 && f > 0.0 {
            f64::INFINITY
        } else {
            res
        }
    })
}

fn builtin_mantissa(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    lift_numeric(i, x, |f| gomath::frexp(f).0)
}

fn builtin_exponent(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    lift_numeric(i, x, |f| f64::from(gomath::frexp(f).1))
}

fn builtin_round(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    lift_numeric(i, x, f64::round)
}

fn builtin_is_even(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    lift_numeric_to_boolean(i, x, |f| f.trunc() % 2.0 == 0.0)
}

fn builtin_is_odd(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    lift_numeric_to_boolean(i, x, |f| f.trunc() % 2.0 != 0.0)
}

fn builtin_is_integer(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    lift_numeric_to_boolean(i, x, |f| f.fract() == 0.0)
}

fn builtin_is_decimal(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    lift_numeric_to_boolean(i, x, |f| f.fract() != 0.0)
}

/// IEEE-754 double precision floats can safely store integers in the range
/// [-2**53+1, 2**53-1].  We restrict bitwise operations to arguments in this
/// range, since operating on larger values is likely to be a mistake.  See
/// <https://jsonnet.org/ref/language.html#number>.
const MAX_SAFE_INT_VALUE: f64 = ((1u64 << 53) - 1) as f64;
const MIN_SAFE_INT_VALUE: f64 = -MAX_SAFE_INT_VALUE;

fn lift_bitwise(
    i: &mut Interpreter,
    xv: Value,
    yv: Value,
    positive_right_arg: bool,
    f: impl Fn(i64, i64) -> i64,
) -> EvalResult<Value> {
    let x = i.get_number(&xv)?;
    let y = i.get_number(&yv)?;
    for arg in [x, y] {
        if !(MIN_SAFE_INT_VALUE..=MAX_SAFE_INT_VALUE).contains(&arg) {
            let msg = format!(
                "Bitwise operator argument {} outside of range [{}, {}]",
                gofmt::format_float(arg),
                MIN_SAFE_INT_VALUE as i64,
                MAX_SAFE_INT_VALUE as i64
            );
            return Err(Error::Runtime(RuntimeError::new(
                msg,
                i.get_current_stack_trace(),
            )));
        }
    }
    if positive_right_arg && y < 0.0 {
        return Err(Error::Runtime(RuntimeError::new(
            "Shift by negative exponent.",
            i.get_current_stack_trace(),
        )));
    }
    make_double_check(
        i,
        f(gomath::float_to_i64(x), gomath::float_to_i64(y)) as f64,
    )
}

fn builtin_shift_l(i: &mut Interpreter, x: Value, y: Value) -> EvalResult<Value> {
    lift_bitwise(i, x, y, true, |x, y| x.wrapping_shl((y % 64) as u32))
}

fn builtin_shift_r(i: &mut Interpreter, x: Value, y: Value) -> EvalResult<Value> {
    lift_bitwise(i, x, y, true, |x, y| x.wrapping_shr((y % 64) as u32))
}

fn builtin_bitwise_and(i: &mut Interpreter, x: Value, y: Value) -> EvalResult<Value> {
    lift_bitwise(i, x, y, false, |x, y| x & y)
}

fn builtin_bitwise_or(i: &mut Interpreter, x: Value, y: Value) -> EvalResult<Value> {
    lift_bitwise(i, x, y, false, |x, y| x | y)
}

fn builtin_bitwise_xor(i: &mut Interpreter, x: Value, y: Value) -> EvalResult<Value> {
    lift_bitwise(i, x, y, false, |x, y| x ^ y)
}

fn builtin_object_fields_ex(
    i: &mut Interpreter,
    objv: Value,
    include_hidden_v: Value,
) -> EvalResult<Value> {
    let obj = i.get_object(&objv)?;
    let include_hidden = i.get_boolean(&include_hidden_v)?;
    let fields = object_fields_sorted(&obj, Hidden::from_bool(include_hidden));
    let elems = fields
        .iter()
        .map(|fieldname| CachedThunk::ready(Value::str(fieldname)))
        .collect();
    Ok(Value::Array(ArrayValue::new(elems)))
}

fn builtin_object_has_ex(
    i: &mut Interpreter,
    objv: Value,
    fnamev: Value,
    include_hidden_v: Value,
) -> EvalResult<Value> {
    let obj = i.get_object(&objv)?;
    let fname = i.get_string(&fnamev)?;
    let include_hidden = i.get_boolean(&include_hidden_v)?;
    let h = Hidden::from_bool(include_hidden);

    let has_field = match object_fields_visibility(&obj).get(&fname.to_string_value()) {
        Some(hide) => h == Hidden::With || *hide != crate::ast::ObjectFieldHide::Hidden,
        None => false,
    };

    Ok(Value::Boolean(has_field))
}

fn builtin_pow(i: &mut Interpreter, basev: Value, expv: Value) -> EvalResult<Value> {
    lift_numeric2(i, basev, expv, gomath::pow)
}

fn builtin_substr(
    i: &mut Interpreter,
    input_str: Value,
    input_from: Value,
    input_len: Value,
) -> EvalResult<Value> {
    let runtime_error = |i: &Interpreter, msg: String| {
        Error::Runtime(RuntimeError::new(msg, i.get_current_stack_trace()))
    };

    let str_v = match i.get_string(&input_str) {
        Ok(str_v) => str_v,
        Err(_) => {
            let msg = format!(
                "substr first parameter should be a string, got {}",
                input_str.type_name()
            );
            return Err(runtime_error(i, msg));
        }
    };

    let from_v = match i.get_number(&input_from) {
        Ok(from_v) => from_v,
        Err(_) => {
            let msg = format!(
                "substr second parameter should be a number, got {}",
                input_from.type_name()
            );
            return Err(runtime_error(i, msg));
        }
    };

    if from_v % 1.0 != 0.0 {
        let msg = format!(
            "substr second parameter should be an integer, got {}",
            gofmt::format_float_fixed(from_v)
        );
        return Err(runtime_error(i, msg));
    }

    if from_v < 0.0 {
        let msg = format!(
            "substr second parameter should be greater than zero, got {}",
            gofmt::format_float_fixed(from_v)
        );
        return Err(runtime_error(i, msg));
    }

    let len_v = match i.get_number(&input_len) {
        Ok(len_v) => len_v,
        Err(_) => {
            let msg = format!(
                "substr third parameter should be a number, got {}",
                input_len.type_name()
            );
            return Err(runtime_error(i, msg));
        }
    };

    let len_int = match i.get_int(&Value::Number(len_v)) {
        Ok(len_int) => len_int,
        Err(_) => {
            let msg = format!(
                "substr third parameter should be an integer, got {}",
                gofmt::format_float_fixed(len_v)
            );
            return Err(runtime_error(i, msg));
        }
    };

    if len_int < 0 {
        let msg = format!(
            "substr third parameter should be greater than zero, got {}",
            len_int
        );
        return Err(runtime_error(i, msg));
    }

    let from_int = from_v as usize;
    let str_str = str_v.runes();

    let mut end_index = from_int + len_int as usize;

    if end_index > str_str.len() {
        end_index = str_str.len();
    }

    if from_int > str_str.len() {
        return Ok(Value::str(""));
    }
    Ok(Value::from_runes(str_str[from_int..end_index].to_vec()))
}

/// Splits a string like Go's `strings.SplitN`.
fn go_split_n(s: &str, sep: &str, n: i64) -> Vec<String> {
    if n < 0 {
        return s.split(sep).map(|part| part.to_string()).collect();
    }
    if n == 0 {
        return Vec::new();
    }
    s.splitn(n as usize, sep)
        .map(|part| part.to_string())
        .collect()
}

fn builtin_split_limit(
    i: &mut Interpreter,
    strv: Value,
    cv: Value,
    max_splits_v: Value,
) -> EvalResult<Value> {
    let str_val = i.get_string(&strv)?;
    let c = i.get_string(&cv)?;
    let max_splits = i.get_int(&max_splits_v)?;
    if max_splits < -1 {
        return Err(i.error(format!(
            "std.splitLimit third parameter should be -1 or non-negative, got {}",
            max_splits
        )));
    }
    let s_str = str_val.to_string_value();
    let s_c = c.to_string_value();
    if s_c.is_empty() {
        return Err(i.error(format!(
            "std.splitLimit second parameter should have length 1 or greater, got {}",
            s_c.len()
        )));
    }

    // The convention is slightly different from Go's SplitN (the meaning of
    // non-negative values is shifted by one).
    let strs = if max_splits == -1 {
        go_split_n(&s_str, &s_c, -1)
    } else {
        go_split_n(&s_str, &s_c, max_splits as i64 + 1)
    };
    let res = strs
        .iter()
        .map(|s| CachedThunk::ready(Value::str(s)))
        .collect();

    Ok(Value::Array(ArrayValue::new(res)))
}

fn builtin_split_limit_r(
    i: &mut Interpreter,
    strv: Value,
    cv: Value,
    max_splits_v: Value,
) -> EvalResult<Value> {
    let str_val = i.get_string(&strv)?;
    let c = i.get_string(&cv)?;
    let max_splits = i.get_int(&max_splits_v)?;
    if max_splits < -1 {
        return Err(i.error(format!(
            "std.splitLimitR third parameter should be -1 or non-negative, got {}",
            max_splits
        )));
    }
    let mut s_str = str_val.to_string_value();
    let s_c = c.to_string_value();
    if s_c.is_empty() {
        return Err(i.error(format!(
            "std.splitLimitR second parameter should have length 1 or greater, got {}",
            s_c.len()
        )));
    }

    let mut count = s_str.matches(&s_c).count();
    if max_splits > -1 && count > max_splits as usize {
        count = max_splits as usize;
    }
    let mut strs = vec![String::new(); count + 1];
    for index in (1..=count).rev() {
        let pos = s_str.rfind(&s_c).expect("separator was counted");
        strs[index] = s_str[pos + s_c.len()..].to_string();
        s_str.truncate(pos);
    }
    strs[0] = s_str;
    let res = strs
        .iter()
        .map(|s| CachedThunk::ready(Value::str(s)))
        .collect();

    Ok(Value::Array(ArrayValue::new(res)))
}

fn builtin_str_replace(
    i: &mut Interpreter,
    strv: Value,
    fromv: Value,
    tov: Value,
) -> EvalResult<Value> {
    let str_val = i.get_string(&strv)?;
    let from = i.get_string(&fromv)?;
    let to = i.get_string(&tov)?;
    let s_str = str_val.to_string_value();
    let s_from = from.to_string_value();
    let s_to = to.to_string_value();
    if s_from.is_empty() {
        return Err(i.error("'from' string must not be zero length."));
    }
    Ok(Value::str(&s_str.replace(&s_from, &s_to)))
}

fn builtin_is_empty(i: &mut Interpreter, strv: Value) -> EvalResult<Value> {
    let str_val = i.get_string(&strv)?;
    Ok(Value::Boolean(str_val.is_empty()))
}

/// Compares two strings ignoring case, like Go's `strings.EqualFold`.
fn equal_fold(a: &str, b: &str) -> bool {
    let fold = |c: char| c.to_lowercase().next().unwrap_or(c);
    let mut a_chars = a.chars();
    let mut b_chars = b.chars();
    loop {
        match (a_chars.next(), b_chars.next()) {
            (None, None) => return true,
            (Some(x), Some(y)) => {
                if x != y && fold(x) != fold(y) {
                    return false;
                }
            }
            _ => return false,
        }
    }
}

fn builtin_equals_ignore_case(i: &mut Interpreter, sv1: Value, sv2: Value) -> EvalResult<Value> {
    let s1 = i.get_string(&sv1)?;
    let s2 = i.get_string(&sv2)?;
    Ok(Value::Boolean(equal_fold(
        &s1.to_string_value(),
        &s2.to_string_value(),
    )))
}

fn builtin_trim(i: &mut Interpreter, strv: Value) -> EvalResult<Value> {
    let str_val = i.get_string(&strv)?;
    let s_str = str_val.to_string_value();
    Ok(Value::str(s_str.trim_matches(go_is_space)))
}

/// Whether a character is whitespace according to Go's `unicode.IsSpace`.
fn go_is_space(c: char) -> bool {
    matches!(
        c,
        '\t' | '\n' | '\u{b}' | '\u{c}' | '\r' | ' ' | '\u{85}' | '\u{a0}'
    ) || c.is_whitespace()
}

fn base64_decode_go_bytes(i: &Interpreter, s: &str) -> EvalResult<Vec<u8>> {
    let str_len = s.len();
    if !str_len.is_multiple_of(4) {
        let msg = format!(
            "input string appears not to be a base64 encoded string. Wrong length found ({})",
            str_len
        );
        return Err(Error::Runtime(RuntimeError::new(
            msg,
            i.get_current_stack_trace(),
        )));
    }

    match base64::engine::general_purpose::STANDARD.decode(s) {
        Ok(decoded) => Ok(decoded),
        Err(err) => Err(i.error(format!("failed to decode: {}", go_base64_error(s, &err)))),
    }
}

/// Formats a base64 decoding error like Go's `encoding/base64` does.
fn go_base64_error(s: &str, err: &base64::DecodeError) -> String {
    let position = match err {
        base64::DecodeError::InvalidByte(pos, _) => *pos,
        base64::DecodeError::InvalidLastSymbol(pos, _) => *pos,
        base64::DecodeError::InvalidLength(_) => s.len() / 4 * 4,
        base64::DecodeError::InvalidPadding => s.len(),
    };
    format!("illegal base64 data at input byte {}", position)
}

fn builtin_base64_decode_bytes(i: &mut Interpreter, input: Value) -> EvalResult<Value> {
    let v_str = match i.get_string(&input) {
        Ok(v_str) => v_str,
        Err(_) => {
            let msg = format!(
                "base64DecodeBytes requires a string, got {}",
                input.type_name()
            );
            return Err(Error::Runtime(RuntimeError::new(
                msg,
                i.get_current_stack_trace(),
            )));
        }
    };

    let decoded_bytes = base64_decode_go_bytes(i, &v_str.to_string_value())?;

    let res = decoded_bytes
        .iter()
        .map(|byte| CachedThunk::ready(Value::Number(*byte as f64)))
        .collect();

    Ok(Value::Array(ArrayValue::new(res)))
}

fn builtin_base64_decode(i: &mut Interpreter, input: Value) -> EvalResult<Value> {
    let v_str = match i.get_string(&input) {
        Ok(v_str) => v_str,
        Err(_) => {
            let msg = format!(
                "base64DecodeBytes requires a string, got {}",
                input.type_name()
            );
            return Err(Error::Runtime(RuntimeError::new(
                msg,
                i.get_current_stack_trace(),
            )));
        }
    };

    let decoded_bytes = base64_decode_go_bytes(i, &v_str.to_string_value())?;

    Ok(Value::str(&String::from_utf8_lossy(&decoded_bytes)))
}

fn builtin_ugly_object_flat_merge(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    // It would probably be way less hacky, with better error messages and
    // better performance, to keep comprehensions in the AST.
    let objarr = i.get_array(&x)?;
    let mut new_fields: HashMap<String, SimpleObjectField> = HashMap::new();
    for elem in objarr.elements.iter() {
        let value = elem.get_value(i)?;
        let obj = i.get_object(&value)?;

        // Starts getting ugly - we mess with object internals.
        let simple_obj = match &*obj.uncached {
            UncachedObject::Simple(simple) => simple,
            _ => unreachable!("object comprehension field is not a simple object"),
        };

        assert!(
            simple_obj.locals.is_empty(),
            "locals should have been desugared in object comprehension"
        );

        // There is only one field, really.
        for (field_name, field_val) in simple_obj.fields.iter() {
            if new_fields.contains_key(field_name) {
                return Err(i.error(duplicate_field_name_err_msg(field_name)));
            }

            new_fields.insert(
                field_name.clone(),
                SimpleObjectField {
                    hide: field_val.hide,
                    field: Rc::new(UnboundField::WithBindings {
                        inner: field_val.field.clone(),
                        bindings: simple_obj.up_values.clone(),
                    }),
                },
            );
        }
    }

    Ok(Value::Object(ObjectValue::simple(
        Rc::new(BindingFrame::new()),
        new_fields,
        // No asserts allowed.
        Vec::new(),
        Vec::new(),
    )))
}

fn builtin_parse_json(i: &mut Interpreter, str_val: Value) -> EvalResult<Value> {
    let sval = i.get_string(&str_val)?;
    let s = sval.to_string_value();
    match crate::json::parse(&s) {
        Ok(json) => i.json_to_value(&json),
        Err(err) => Err(i.error(format!("failed to parse JSON: {}", err))),
    }
}

fn builtin_parse_yaml(i: &mut Interpreter, str_val: Value) -> EvalResult<Value> {
    let sval = i.get_string(&str_val)?;
    let s = sval.to_string_value();

    let (elems, is_stream) = match yaml::parse_documents(&s) {
        Ok(result) => result,
        Err(err) => return Err(i.error(format!("failed to parse YAML: {}", err))),
    };

    if elems.is_empty() {
        return Ok(Value::Null);
    }
    if is_stream {
        return i.json_to_value(&Json::Array(elems));
    }
    i.json_to_value(&elems[0])
}

fn builtin_escape_string_json(i: &mut Interpreter, v: Value) -> EvalResult<Value> {
    let s = value_to_string(i, v)?;
    Ok(Value::str(&unparse_string(&s)))
}

fn builtin_ext_var(i: &mut Interpreter, name: Value) -> EvalResult<Value> {
    let str_val = i.get_string(&name)?;
    let index = str_val.to_string_value();
    match i.ext_vars.get(&index) {
        Some(thunk) => {
            let thunk = thunk.clone();
            thunk.get_value(i)
        }
        None => Err(i.error(format!("Undefined external variable: {}", index))),
    }
}

fn builtin_min_array(i: &mut Interpreter, arguments: Vec<Option<Value>>) -> EvalResult<Value> {
    let arrv = arguments[0].clone().expect("minArray without an array");
    let key_fv = arguments[1]
        .clone()
        .expect("minArray without a key function");
    let on_empty = arguments[2].clone();

    let arr = i.get_array(&arrv)?;
    let key_f = i.get_function(&key_fv)?;
    let num = arr.len();
    if num == 0 {
        return match on_empty {
            None => Err(i.error("Expected at least one element in array. Got none")),
            Some(on_empty) => Ok(on_empty),
        };
    }
    let mut min_val = arr.elements[0].get_value(i)?;
    let mut min_val_key = i.call_function(
        &key_f,
        CallArguments::positional(vec![arr.elements[0].clone()]),
    )?;
    for index in 1..num {
        let current = arr.elements[index].get_value(i)?;
        let current_key = i.call_function(
            &key_f,
            CallArguments::positional(vec![arr.elements[index].clone()]),
        )?;
        if value_cmp(i, &min_val_key, &current_key)? == Ordering::Greater {
            min_val = current;
            min_val_key = current_key;
        }
    }
    Ok(min_val)
}

fn builtin_max_array(i: &mut Interpreter, arguments: Vec<Option<Value>>) -> EvalResult<Value> {
    let arrv = arguments[0].clone().expect("maxArray without an array");
    let key_fv = arguments[1]
        .clone()
        .expect("maxArray without a key function");
    let on_empty = arguments[2].clone();

    let arr = i.get_array(&arrv)?;
    let key_f = i.get_function(&key_fv)?;
    let num = arr.len();
    if num == 0 {
        return match on_empty {
            None => Err(i.error("Expected at least one element in array. Got none")),
            Some(on_empty) => Ok(on_empty),
        };
    }
    let mut max_val = arr.elements[0].get_value(i)?;
    let mut max_val_key = i.call_function(
        &key_f,
        CallArguments::positional(vec![arr.elements[0].clone()]),
    )?;
    for index in 1..num {
        let current = arr.elements[index].get_value(i)?;
        let current_key = i.call_function(
            &key_f,
            CallArguments::positional(vec![arr.elements[index].clone()]),
        )?;
        if value_cmp(i, &max_val_key, &current_key)? == Ordering::Less {
            max_val = current;
            max_val_key = current_key;
        }
    }
    Ok(max_val)
}

fn builtin_native(i: &mut Interpreter, name: Value) -> EvalResult<Value> {
    let str_val = i.get_string(&name)?;
    let index = str_val.to_string_value();
    match i.native_funcs.get(&index) {
        Some(f) => Ok(Value::Func(Rc::new(FuncValue::Native(f.clone())))),
        None => Ok(Value::Null),
    }
}

fn builtin_sum(i: &mut Interpreter, arrv: Value) -> EvalResult<Value> {
    let arr = i.get_array(&arrv)?;
    let mut sum = 0.0;
    for elem in arr.elements.iter() {
        let elem_value = elem.get_value(i)?;
        sum += i.get_number(&elem_value)?;
    }
    Ok(Value::Number(sum))
}

fn builtin_avg(i: &mut Interpreter, arrv: Value) -> EvalResult<Value> {
    let arr = i.get_array(&arrv)?;

    let len = arr.len() as f64;
    if len == 0.0 {
        return Err(i.error("Cannot calculate average of an empty array."));
    }

    let sum_value = builtin_sum(i, arrv)?;
    let sum = i.get_number(&sum_value)?;

    Ok(Value::Number(sum / len))
}

fn builtin_contains(i: &mut Interpreter, arrv: Value, ev: Value) -> EvalResult<Value> {
    let arr = i.get_array(&arrv)?;
    for elem in arr.elements.iter() {
        let val = elem.get_value(i)?;
        if raw_equals(i, &val, &ev)? {
            return Ok(Value::Boolean(true));
        }
    }
    Ok(Value::Boolean(false))
}

fn builtin_remove(i: &mut Interpreter, arrv: Value, ev: Value) -> EvalResult<Value> {
    let arr = i.get_array(&arrv)?;
    for (idx, elem) in arr.elements.iter().enumerate() {
        let val = elem.get_value(i)?;
        if raw_equals(i, &val, &ev)? {
            return builtin_remove_at(i, arrv.clone(), Value::number_from_int(idx as i64));
        }
    }
    Ok(Value::Array(arr))
}

fn builtin_remove_at(i: &mut Interpreter, arrv: Value, idxv: Value) -> EvalResult<Value> {
    let arr = i.get_array(&arrv)?;
    let idx = i.get_int(&idxv)?;

    if idx < 0 || idx as usize >= arr.len() {
        return Err(i.error(format!(
            "Index {} out of bounds, not within [0, {})",
            idx,
            arr.len()
        )));
    }
    let idx = idx as usize;
    let mut new_arr = Vec::with_capacity(arr.len() - 1);
    new_arr.extend(arr.elements[..idx].iter().cloned());
    new_arr.extend(arr.elements[idx + 1..].iter().cloned());
    Ok(Value::Array(ArrayValue::new(new_arr)))
}

fn builtin_object_remove_key(i: &mut Interpreter, objv: Value, keyv: Value) -> EvalResult<Value> {
    let obj = i.get_object(&objv)?;
    let key = i.get_string(&keyv)?;

    Ok(Value::Object(ObjectValue::restricted(
        &obj,
        &key.to_string_value(),
    )))
}

fn builtin_is_null(_i: &mut Interpreter, v: Value) -> EvalResult<Value> {
    Ok(Value::Boolean(matches!(v, Value::Null)))
}

fn builtin_parse_int(i: &mut Interpreter, x: Value) -> EvalResult<Value> {
    let str_val = i.get_string(&x)?;
    let s = str_val.to_string_value();
    match parse_go_int(&s) {
        Some(res) => Ok(Value::Number(res as f64)),
        None => Err(i.error(format!("{} is not a base 10 integer", s))),
    }
}

/// Parses a base 10 integer like Go's `strconv.ParseInt(s, 10, 64)`.
fn parse_go_int(s: &str) -> Option<i64> {
    let digits = s.strip_prefix(['+', '-']).unwrap_or(s);
    if digits.is_empty() || !digits.bytes().all(|b| b.is_ascii_digit()) {
        return None;
    }
    s.parse::<i64>().ok()
}

// Operator dispatch
// -------------------------------------

/// Applies a binary operator.  Note that `%` and `in` are desugared instead of
/// being handled here, and that `&&` and `||` have shortcut semantics and are
/// handled by the interpreter.
pub fn binary_op(i: &mut Interpreter, op: BinaryOp, x: Value, y: Value) -> EvalResult<Value> {
    match op {
        BinaryOp::Mult => builtin_mult(i, x, y),
        BinaryOp::Div => builtin_div(i, x, y),
        BinaryOp::Plus => builtin_plus(i, x, y),
        BinaryOp::Minus => builtin_minus(i, x, y),
        BinaryOp::ShiftL => builtin_shift_l(i, x, y),
        BinaryOp::ShiftR => builtin_shift_r(i, x, y),
        BinaryOp::Greater => builtin_greater(i, x, y),
        BinaryOp::GreaterEq => builtin_greater_eq(i, x, y),
        BinaryOp::Less => builtin_less(i, x, y),
        BinaryOp::LessEq => builtin_less_eq(i, x, y),
        BinaryOp::ManifestEqual => builtin_equals(i, x, y),
        BinaryOp::ManifestUnequal => builtin_not_equals(i, x, y),
        BinaryOp::BitwiseAnd => builtin_bitwise_and(i, x, y),
        BinaryOp::BitwiseXor => builtin_bitwise_xor(i, x, y),
        BinaryOp::BitwiseOr => builtin_bitwise_or(i, x, y),
        BinaryOp::Percent | BinaryOp::In | BinaryOp::And | BinaryOp::Or => {
            unreachable!("operator {} is not handled here", op.as_str())
        }
    }
}

/// Applies a unary operator.
pub fn unary_op(i: &mut Interpreter, op: UnaryOp, x: Value) -> EvalResult<Value> {
    match op {
        UnaryOp::Not => builtin_negation(i, x),
        UnaryOp::BitwiseNot => builtin_bit_neg(i, x),
        UnaryOp::Plus => builtin_unary_plus(i, x),
        UnaryOp::Minus => builtin_unary_minus(i, x),
    }
}

// Builtin function infrastructure
// -------------------------------------

/// The implementation of a builtin function.
pub enum BuiltinFunc {
    Unary(fn(&mut Interpreter, Value) -> EvalResult<Value>),
    Binary(fn(&mut Interpreter, Value, Value) -> EvalResult<Value>),
    Ternary(fn(&mut Interpreter, Value, Value, Value) -> EvalResult<Value>),
    General(fn(&mut Interpreter, Vec<Option<Value>>) -> EvalResult<Value>),
}

/// A function of the standard library that is implemented natively.
pub struct Builtin {
    pub name: &'static str,
    params: Vec<Identifier>,
    /// The defaults of optional parameters.  Note that they are values rather
    /// than AST nodes, which spares us unnecessary evaluation.
    defaults: Vec<Option<Value>>,
    /// Whether a parameter is optional even though it has no default value.
    non_value_default: Vec<bool>,
    func: BuiltinFunc,
}

impl std::fmt::Debug for Builtin {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.debug_struct("Builtin").field("name", &self.name).finish()
    }
}

impl Builtin {
    pub fn parameters(&self) -> Vec<NamedParameter> {
        self.params
            .iter()
            .enumerate()
            .map(|(index, name)| NamedParameter {
                name: name.clone(),
                // The node itself is not actually used because the default
                // value is used instead.  The only reason we don't leave it
                // empty is because argument checking uses it to indicate that
                // the parameter is optional.
                default_arg: if self.defaults[index].is_some() || self.non_value_default[index] {
                    Some(Rc::new(Expr::LiteralNull(LiteralNull {
                        base: NodeBase::default(),
                    })))
                } else {
                    None
                },
            })
            .collect()
    }
}

/// Binds the arguments of a call to the parameters of a function.
pub fn flatten_args(
    args: CallArguments,
    params: &[NamedParameter],
    defaults: &[Option<Value>],
) -> Vec<Option<ThunkRef>> {
    let mut flat_args: Vec<Option<ThunkRef>> = vec![None; params.len()];

    // Bind positional arguments.
    for (index, arg) in args.positional.into_iter().enumerate() {
        flat_args[index] = Some(arg);
    }
    // Bind named arguments.
    for arg in args.named {
        if let Some(index) = params.iter().position(|param| param.name == arg.name) {
            flat_args[index] = Some(arg.thunk);
        }
    }
    // Bind defaults for unsatisfied named parameters.
    for (index, flat_arg) in flat_args.iter_mut().enumerate() {
        if flat_arg.is_none() {
            if let Some(Some(default)) = defaults.get(index) {
                *flat_arg = Some(CachedThunk::ready(default.clone()));
            }
        }
    }
    flat_args
}

/// Evaluates a call to a builtin function.
pub fn eval_builtin_call(
    i: &mut Interpreter,
    builtin: &Rc<Builtin>,
    args: CallArguments,
) -> EvalResult<Value> {
    let params = builtin.parameters();
    let flat_args = flatten_args(args, &params, &builtin.defaults);
    let mut values: Vec<Option<Value>> = Vec::with_capacity(flat_args.len());
    for arg in flat_args {
        match arg {
            Some(thunk) => values.push(Some(thunk.get_value(i)?)),
            None => values.push(None),
        }
    }
    let missing = || unreachable!("builtin called with a missing argument");
    match builtin.func {
        BuiltinFunc::Unary(f) => {
            let x = values[0].clone().unwrap_or_else(missing);
            f(i, x)
        }
        BuiltinFunc::Binary(f) => {
            let x = values[0].clone().unwrap_or_else(missing);
            let y = values[1].clone().unwrap_or_else(missing);
            f(i, x, y)
        }
        BuiltinFunc::Ternary(f) => {
            let x = values[0].clone().unwrap_or_else(missing);
            let y = values[1].clone().unwrap_or_else(missing);
            let z = values[2].clone().unwrap_or_else(missing);
            f(i, x, y, z)
        }
        BuiltinFunc::General(f) => f(i, values),
    }
}

/// The registry of the builtin functions of the standard library.
pub struct Builtins {
    functions: Vec<(&'static str, Rc<Builtin>)>,
}

fn unary(
    name: &'static str,
    params: &[&str],
    func: fn(&mut Interpreter, Value) -> EvalResult<Value>,
) -> (&'static str, Rc<Builtin>) {
    make_builtin(name, params, BuiltinFunc::Unary(func))
}

fn binary(
    name: &'static str,
    params: &[&str],
    func: fn(&mut Interpreter, Value, Value) -> EvalResult<Value>,
) -> (&'static str, Rc<Builtin>) {
    make_builtin(name, params, BuiltinFunc::Binary(func))
}

fn ternary(
    name: &'static str,
    params: &[&str],
    func: fn(&mut Interpreter, Value, Value, Value) -> EvalResult<Value>,
) -> (&'static str, Rc<Builtin>) {
    make_builtin(name, params, BuiltinFunc::Ternary(func))
}

fn make_builtin(
    name: &'static str,
    params: &[&str],
    func: BuiltinFunc,
) -> (&'static str, Rc<Builtin>) {
    let params: Vec<Identifier> = params.iter().map(|p| Rc::from(*p)).collect();
    let defaults = vec![None; params.len()];
    let non_value_default = vec![false; params.len()];
    (
        name,
        Rc::new(Builtin {
            name,
            params,
            defaults,
            non_value_default,
            func,
        }),
    )
}

/// A parameter of a general builtin, which may be optional.
struct GeneralParam {
    name: &'static str,
    default_value: Option<Value>,
    non_value_default: bool,
}

fn param(name: &'static str) -> GeneralParam {
    GeneralParam {
        name,
        default_value: None,
        non_value_default: false,
    }
}

fn param_default(name: &'static str, default_value: Value) -> GeneralParam {
    GeneralParam {
        name,
        default_value: Some(default_value),
        non_value_default: false,
    }
}

fn param_optional(name: &'static str) -> GeneralParam {
    GeneralParam {
        name,
        default_value: None,
        non_value_default: true,
    }
}

fn general(
    name: &'static str,
    params: Vec<GeneralParam>,
    func: fn(&mut Interpreter, Vec<Option<Value>>) -> EvalResult<Value>,
) -> (&'static str, Rc<Builtin>) {
    let defaults = params.iter().map(|p| p.default_value.clone()).collect();
    let non_value_default = params.iter().map(|p| p.non_value_default).collect();
    let params = params.iter().map(|p| Rc::from(p.name)).collect();
    (
        name,
        Rc::new(Builtin {
            name,
            params,
            defaults,
            non_value_default,
            func: BuiltinFunc::General(func),
        }),
    )
}

impl Builtins {
    pub fn new() -> Builtins {
        let builtin_id = unary("id", &["x"], builtin_identity);
        let function_id = Value::Func(Rc::new(FuncValue::Builtin(builtin_id.1.clone())));

        let functions = vec![
            builtin_id,
            unary("extVar", &["x"], builtin_ext_var),
            unary("length", &["x"], builtin_length),
            unary("toString", &["a"], builtin_to_string),
            unary("escapeStringJson", &["str_"], builtin_escape_string_json),
            binary("trace", &["str", "rest"], builtin_trace),
            binary("makeArray", &["sz", "func"], builtin_make_array),
            binary("flatMap", &["func", "arr"], builtin_flat_map),
            binary("join", &["sep", "arr"], builtin_join),
            unary("reverse", &["arr"], builtin_reverse),
            binary("filter", &["func", "arr"], builtin_filter),
            ternary("foldl", &["func", "arr", "init"], builtin_foldl),
            ternary("foldr", &["func", "arr", "init"], builtin_foldr),
            binary("member", &["arr", "x"], builtin_member),
            binary("remove", &["arr", "elem"], builtin_remove),
            binary("removeAt", &["arr", "i"], builtin_remove_at),
            binary("range", &["from", "to"], builtin_range),
            binary("primitiveEquals", &["x", "y"], primitive_equals),
            binary("equals", &["x", "y"], builtin_equals),
            binary(
                "objectFieldsEx",
                &["obj", "hidden"],
                builtin_object_fields_ex,
            ),
            ternary(
                "objectHasEx",
                &["obj", "fname", "hidden"],
                builtin_object_has_ex,
            ),
            binary(
                "objectRemoveKey",
                &["obj", "key"],
                builtin_object_remove_key,
            ),
            unary("type", &["x"], builtin_type),
            unary("char", &["n"], builtin_char),
            unary("codepoint", &["str"], builtin_codepoint),
            unary("ceil", &["x"], builtin_ceil),
            unary("floor", &["x"], builtin_floor),
            unary("sqrt", &["x"], builtin_sqrt),
            binary("hypot", &["x", "y"], builtin_hypot),
            unary("sin", &["x"], builtin_sin),
            unary("cos", &["x"], builtin_cos),
            unary("tan", &["x"], builtin_tan),
            unary("asin", &["x"], builtin_asin),
            unary("acos", &["x"], builtin_acos),
            unary("atan", &["x"], builtin_atan),
            binary("atan2", &["y", "x"], builtin_atan2),
            unary("log", &["x"], builtin_log),
            unary("exp", &["x"], builtin_exp),
            unary("mantissa", &["x"], builtin_mantissa),
            unary("exponent", &["x"], builtin_exponent),
            unary("round", &["x"], builtin_round),
            unary("isEven", &["x"], builtin_is_even),
            unary("isOdd", &["x"], builtin_is_odd),
            unary("isInteger", &["x"], builtin_is_integer),
            unary("isDecimal", &["x"], builtin_is_decimal),
            binary("pow", &["x", "n"], builtin_pow),
            binary("modulo", &["x", "y"], builtin_modulo),
            unary("md5", &["s"], builtin_md5),
            unary("sha1", &["s"], builtin_sha1),
            unary("sha256", &["s"], builtin_sha256),
            unary("sha512", &["s"], builtin_sha512),
            unary("sha3", &["s"], builtin_sha3),
            binary("xnor", &["x", "y"], builtin_xnor),
            binary("xor", &["x", "y"], builtin_xor),
            binary("lstripChars", &["str", "chars"], builtin_lstrip_chars),
            binary("rstripChars", &["str", "chars"], builtin_rstrip_chars),
            binary("stripChars", &["str", "chars"], builtin_strip_chars),
            ternary("substr", &["str", "from", "len"], builtin_substr),
            ternary(
                "splitLimit",
                &["str", "c", "maxsplits"],
                builtin_split_limit,
            ),
            ternary(
                "splitLimitR",
                &["str", "c", "maxsplits"],
                builtin_split_limit_r,
            ),
            ternary("strReplace", &["str", "from", "to"], builtin_str_replace),
            unary("isEmpty", &["str"], builtin_is_empty),
            binary(
                "equalsIgnoreCase",
                &["str1", "str2"],
                builtin_equals_ignore_case,
            ),
            unary("trim", &["str"], builtin_trim),
            unary("base64Decode", &["str"], builtin_base64_decode),
            unary("base64DecodeBytes", &["str"], builtin_base64_decode_bytes),
            unary("parseInt", &["str"], builtin_parse_int),
            unary("parseJson", &["str"], builtin_parse_json),
            unary("parseYaml", &["str"], builtin_parse_yaml),
            general(
                "manifestJsonEx",
                vec![
                    param("value"),
                    param("indent"),
                    param_default("newline", Value::str("\n")),
                    param_default("key_val_sep", Value::str(": ")),
                ],
                builtin_manifest_json_ex,
            ),
            general(
                "manifestTomlEx",
                vec![param("value"), param("indent")],
                builtin_manifest_toml_ex,
            ),
            general(
                "manifestYamlDoc",
                vec![
                    param("value"),
                    param_default("indent_array_in_object", Value::Boolean(false)),
                    param_default("quote_keys", Value::Boolean(true)),
                ],
                builtin_manifest_yaml_doc,
            ),
            unary("base64", &["input"], builtin_base64),
            unary("encodeUTF8", &["str"], builtin_encode_utf8),
            unary("decodeUTF8", &["arr"], builtin_decode_utf8),
            general(
                "sort",
                vec![param("arr"), param_default("keyF", function_id.clone())],
                builtin_sort,
            ),
            general(
                "minArray",
                vec![
                    param("arr"),
                    param_default("keyF", function_id.clone()),
                    param_optional("onEmpty"),
                ],
                builtin_min_array,
            ),
            general(
                "maxArray",
                vec![
                    param("arr"),
                    param_default("keyF", function_id),
                    param_optional("onEmpty"),
                ],
                builtin_max_array,
            ),
            unary("native", &["x"], builtin_native),
            unary("sum", &["arr"], builtin_sum),
            unary("avg", &["arr"], builtin_avg),
            binary("contains", &["arr", "elem"], builtin_contains),
            unary("isNull", &["x"], builtin_is_null),
            // Internal.
            unary("$objectFlatMerge", &["x"], builtin_ugly_object_flat_merge),
            binary("$flatMapArray", &["func", "arr"], builtin_flat_map_array),
        ];

        Builtins { functions }
    }

    pub fn functions(&self) -> &[(&'static str, Rc<Builtin>)] {
        &self.functions
    }
}

impl Default for Builtins {
    fn default() -> Builtins {
        Builtins::new()
    }
}
