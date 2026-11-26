//! The builtin functions, a port of the `builtin` package.

use std::rc::Rc;
use std::sync::OnceLock;

use crate::gojson;
use crate::gotime::{self, Time};
use crate::govalue::{AnyMap, Value};
use crate::runtime::{self, RunResult};
use crate::types::{Kind, Type};

/// How a builtin is implemented.
pub enum Imp {
    /// Compiled inline by the compiler; see `compiler::builtin_node`.
    Predicate,
    /// `builtin.Function.Fast`
    Fast(fn(&Value) -> RunResult<Value>),
    /// `builtin.Function.Func`
    Func(fn(&[Value]) -> RunResult<Value>),
    /// `builtin.Function.Safe`, which also reports how much memory it used.
    Safe(fn(&[Value]) -> RunResult<(Value, u64)>),
}

/// A compile-time check of the argument types, returning the result type.
pub type Validate = fn(&[Option<Type>]) -> Result<Type, String>;

pub struct Function {
    pub name: &'static str,
    pub imp: Imp,
    /// The accepted signatures; the first one is the function's type.
    pub types: Vec<Type>,
    pub validate: Option<Validate>,
    /// Whether argument `i` of the given type must be dereferenced.
    pub deref: Option<fn(usize, &Option<Type>) -> bool>,
}

impl std::fmt::Debug for Function {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.debug_struct("Function")
            .field("name", &self.name)
            .finish()
    }
}

impl Function {
    /// `builtin.Function.Type`
    pub fn signature(&self) -> Type {
        match self.types.first() {
            Some(t) => t.clone(),
            None => Type::variadic_func(vec![Type::any_slice()], vec![Type::Any, Type::Error]),
        }
    }
}

/// All builtins, in declaration order.
pub fn all() -> &'static [Function] {
    static BUILTINS: OnceLock<Vec<Function>> = OnceLock::new();
    BUILTINS.get_or_init(build_all)
}

pub fn lookup(name: &str) -> Option<&'static Function> {
    all().iter().find(|f| f.name == name)
}

/// The names of all builtins.
pub fn names() -> Vec<&'static str> {
    all().iter().map(|f| f.name).collect()
}

// ---------------------------------------------------------------------------
// Argument helpers
// ---------------------------------------------------------------------------

/// How Go describes the dynamic type in a failed interface conversion.
fn dynamic_name(value: &Value) -> String {
    match value {
        Value::Nil => "nil".to_string(),
        other => other.type_name(),
    }
}

fn conversion_error(value: &Value, want: &str) -> String {
    format!(
        "interface conversion: interface {{}} is {}, not {want}",
        dynamic_name(value)
    )
}

fn arg_string(args: &[Value], i: usize) -> RunResult<&str> {
    let value = args.get(i).unwrap_or(&Value::Nil);
    value
        .as_str()
        .ok_or_else(|| conversion_error(value, "string"))
}

fn arg_at(args: &[Value], i: usize) -> &Value {
    args.get(i).unwrap_or(&Value::Nil)
}

/// How `%s` formats a `reflect.Type` that is nil.
fn type_text(t: &Option<Type>) -> String {
    match t {
        Some(t) => t.to_string(),
        None => "%!s(<nil>)".to_string(),
    }
}

/// `builtin.kind`, which dereferences pointers first.
fn type_kind(t: &Option<Type>) -> Kind {
    match t {
        Some(t) => t.deref().kind(),
        None => Kind::Invalid,
    }
}

fn is_numeric_kind(kind: Kind) -> bool {
    matches!(
        kind,
        Kind::Int
            | Kind::Int8
            | Kind::Int16
            | Kind::Int32
            | Kind::Int64
            | Kind::Uint
            | Kind::Uint8
            | Kind::Uint16
            | Kind::Uint32
            | Kind::Uint64
            | Kind::Float32
            | Kind::Float64
    )
}

fn wrong_arg_count(expected: usize, got: usize) -> String {
    format!("invalid number of arguments (expected {expected}, got {got})")
}

// ---------------------------------------------------------------------------
// Validators
// ---------------------------------------------------------------------------

fn validate_len(args: &[Option<Type>]) -> Result<Type, String> {
    if args.len() != 1 {
        return Err(wrong_arg_count(1, args.len()));
    }
    match type_kind(&args[0]) {
        Kind::Array | Kind::Map | Kind::Slice | Kind::String | Kind::Interface => Ok(Type::Int),
        _ => Err(format!(
            "invalid argument for len (type {})",
            type_text(&args[0])
        )),
    }
}

fn validate_abs(args: &[Option<Type>]) -> Result<Type, String> {
    if args.len() != 1 {
        return Err(wrong_arg_count(1, args.len()));
    }
    let kind = type_kind(&args[0]);
    if is_numeric_kind(kind) || kind == Kind::Interface {
        return Ok(args[0].clone().unwrap_or(Type::Any));
    }
    Err(format!(
        "invalid argument for abs (type {})",
        type_text(&args[0])
    ))
}

fn validate_round(name: &str, args: &[Option<Type>]) -> Result<Type, String> {
    if args.len() != 1 {
        return Err(wrong_arg_count(1, args.len()));
    }
    let kind = type_kind(&args[0]);
    if is_numeric_kind(kind) || kind == Kind::Interface {
        return Ok(Type::Float64);
    }
    Err(format!(
        "invalid argument for {name} (type {})",
        type_text(&args[0])
    ))
}

fn validate_ceil(args: &[Option<Type>]) -> Result<Type, String> {
    validate_round("ceil", args)
}

fn validate_floor(args: &[Option<Type>]) -> Result<Type, String> {
    validate_round("floor", args)
}

fn validate_round_fn(args: &[Option<Type>]) -> Result<Type, String> {
    validate_round("round", args)
}

fn validate_int(args: &[Option<Type>]) -> Result<Type, String> {
    if args.len() != 1 {
        return Err(wrong_arg_count(1, args.len()));
    }
    let kind = type_kind(&args[0]);
    if is_numeric_kind(kind) || matches!(kind, Kind::Interface | Kind::String) {
        return Ok(Type::Int);
    }
    Err(format!(
        "invalid argument for int (type {})",
        type_text(&args[0])
    ))
}

fn validate_float(args: &[Option<Type>]) -> Result<Type, String> {
    if args.len() != 1 {
        return Err(wrong_arg_count(1, args.len()));
    }
    let kind = type_kind(&args[0]);
    if is_numeric_kind(kind) || matches!(kind, Kind::Interface | Kind::String) {
        return Ok(Type::Float64);
    }
    Err(format!(
        "invalid argument for float (type {})",
        type_text(&args[0])
    ))
}

fn validate_aggregate(name: &str, args: &[Option<Type>]) -> Result<Type, String> {
    if args.is_empty() {
        return Err(format!("not enough arguments to call {name}"));
    }
    for arg in args {
        match type_kind(arg) {
            Kind::Interface | Kind::Array | Kind::Slice => return Ok(Type::Any),
            kind if is_numeric_kind(kind) => {}
            _ => {
                return Err(format!(
                    "invalid argument for {name} (type {})",
                    type_text(arg)
                ))
            }
        }
    }
    Ok(args[0].clone().unwrap_or(Type::Any))
}

fn validate_max(args: &[Option<Type>]) -> Result<Type, String> {
    validate_aggregate("max", args)
}

fn validate_min(args: &[Option<Type>]) -> Result<Type, String> {
    validate_aggregate("min", args)
}

fn validate_mean(args: &[Option<Type>]) -> Result<Type, String> {
    validate_aggregate("mean", args)
}

fn validate_median(args: &[Option<Type>]) -> Result<Type, String> {
    validate_aggregate("median", args)
}

fn is_location(t: &Option<Type>) -> bool {
    matches!(t, Some(t) if *t == Type::ptr_to(Type::Location))
}

fn validate_now(args: &[Option<Type>]) -> Result<Type, String> {
    if args.is_empty() {
        return Ok(Type::Time);
    }
    if args.len() == 1 && is_location(&args[0]) {
        return Ok(Type::Time);
    }
    Err(format!(
        "invalid number of arguments (expected 0, got {})",
        args.len()
    ))
}

fn validate_date(args: &[Option<Type>]) -> Result<Type, String> {
    if args.is_empty() {
        return Err(format!(
            "invalid number of arguments (expected at least 1, got {})",
            args.len()
        ));
    }
    let rest = if is_location(&args[0]) {
        &args[1..]
    } else {
        args
    };
    if rest.len() > 3 {
        return Err(format!(
            "invalid number of arguments (expected at most 3, got {})",
            rest.len()
        ));
    }
    Ok(Type::Time)
}

fn deref_now(_: usize, _: &Option<Type>) -> bool {
    false
}

fn deref_date(_: usize, arg: &Option<Type>) -> bool {
    !is_location(arg)
}

fn validate_first(args: &[Option<Type>]) -> Result<Type, String> {
    validate_edge("first", args)
}

fn validate_last(args: &[Option<Type>]) -> Result<Type, String> {
    validate_edge("last", args)
}

fn validate_edge(name: &str, args: &[Option<Type>]) -> Result<Type, String> {
    if args.len() != 1 {
        return Err(wrong_arg_count(1, args.len()));
    }
    match type_kind(&args[0]) {
        Kind::Interface => Ok(Type::Any),
        Kind::Slice | Kind::Array => Ok(args[0]
            .as_ref()
            .and_then(|t| t.deref().elem())
            .unwrap_or(Type::Any)),
        _ => Err(format!(
            "cannot get {name} element from {}",
            type_text(&args[0])
        )),
    }
}

fn validate_take(args: &[Option<Type>]) -> Result<Type, String> {
    if args.len() != 2 {
        return Err(wrong_arg_count(2, args.len()));
    }
    match type_kind(&args[0]) {
        Kind::Interface | Kind::Slice | Kind::Array => {}
        _ => return Err(format!("cannot take from {}", type_text(&args[0]))),
    }
    match type_kind(&args[1]) {
        Kind::Interface | Kind::Int | Kind::Int8 | Kind::Int16 | Kind::Int32 | Kind::Int64 => {}
        _ => return Err(format!("cannot take {} elements", type_text(&args[1]))),
    }
    Ok(args[0].clone().unwrap_or(Type::Any))
}

fn validate_keys(args: &[Option<Type>]) -> Result<Type, String> {
    validate_map_to_array("cannot get keys from", args)
}

fn validate_values(args: &[Option<Type>]) -> Result<Type, String> {
    validate_map_to_array("cannot get values from", args)
}

fn validate_map_to_array(message: &str, args: &[Option<Type>]) -> Result<Type, String> {
    if args.len() != 1 {
        return Err(wrong_arg_count(1, args.len()));
    }
    match type_kind(&args[0]) {
        Kind::Interface | Kind::Map => Ok(Type::any_slice()),
        _ => Err(format!("{message} {}", type_text(&args[0]))),
    }
}

fn validate_to_pairs(args: &[Option<Type>]) -> Result<Type, String> {
    if args.len() != 1 {
        return Err(wrong_arg_count(1, args.len()));
    }
    match type_kind(&args[0]) {
        Kind::Interface | Kind::Map => Ok(Type::any_slice()),
        _ => Err(format!("cannot transform {} to pairs", type_text(&args[0]))),
    }
}

fn validate_from_pairs(args: &[Option<Type>]) -> Result<Type, String> {
    if args.len() != 1 {
        return Err(wrong_arg_count(1, args.len()));
    }
    match type_kind(&args[0]) {
        Kind::Interface | Kind::Slice | Kind::Array => Ok(Type::map_of(Type::Any, Type::Any)),
        _ => Err(format!(
            "cannot transform {} from pairs",
            type_text(&args[0])
        )),
    }
}

fn validate_reverse(args: &[Option<Type>]) -> Result<Type, String> {
    validate_array_to_array("cannot reverse", args)
}

fn validate_uniq(args: &[Option<Type>]) -> Result<Type, String> {
    validate_array_to_array("cannot uniq", args)
}

fn validate_flatten(args: &[Option<Type>]) -> Result<Type, String> {
    validate_array_to_array("cannot flatten", args)
}

fn validate_array_to_array(message: &str, args: &[Option<Type>]) -> Result<Type, String> {
    if args.len() != 1 {
        return Err(wrong_arg_count(1, args.len()));
    }
    match type_kind(&args[0]) {
        Kind::Interface | Kind::Slice | Kind::Array => Ok(Type::any_slice()),
        _ => Err(format!("{message} {}", type_text(&args[0]))),
    }
}

fn validate_concat(args: &[Option<Type>]) -> Result<Type, String> {
    if args.is_empty() {
        return Err("invalid number of arguments (expected at least 1, got 0)".to_string());
    }
    for arg in args {
        match type_kind(arg) {
            Kind::Interface | Kind::Slice | Kind::Array => {}
            _ => return Err(format!("cannot concat {}", type_text(arg))),
        }
    }
    Ok(Type::any_slice())
}

// ---------------------------------------------------------------------------
// Implementations
// ---------------------------------------------------------------------------

fn builtin_len(value: &Value) -> RunResult<Value> {
    match value {
        Value::Str(s) => Ok(Value::Int(s.chars().count() as i64)),
        other => match other.length() {
            Some(n) => Ok(Value::Int(n as i64)),
            None => Err(format!(
                "invalid argument for len (type {})",
                dynamic_name(other)
            )),
        },
    }
}

fn builtin_type(value: &Value) -> RunResult<Value> {
    // Named types report their package path and name; everything else falls
    // back to the kind.
    let name = match value {
        Value::Nil => "nil",
        Value::Bool(_) => "bool",
        Value::Int(_) | Value::Int64(_) => "int",
        Value::Uint8(_) => "uint",
        Value::Float(_) => "float",
        Value::Str(_) => "string",
        Value::Duration(_) => "time.Duration",
        Value::Month(_) => "time.Month",
        Value::Weekday(_) => "time.Weekday",
        Value::Time(_) => "time.Time",
        Value::Location(_) | Value::DerefLocation(_) => "time.Location",
        Value::Bytes(_)
        | Value::Array(_)
        | Value::IntArray(_)
        | Value::StrArray(_)
        | Value::Pairs(_) => "array",
        Value::Map(_)
        | Value::AnyKeyMap(_)
        | Value::Groups(_)
        | Value::IntSet(_)
        | Value::StrSet(_) => "map",
        Value::Method(_) => "func",
    };
    Ok(Value::string(name))
}

fn builtin_abs(value: &Value) -> RunResult<Value> {
    match value {
        Value::Float(f) => Ok(Value::Float(if *f < 0.0 { -f } else { *f })),
        Value::Int(i) => Ok(Value::Int(if *i < 0 { -i } else { *i })),
        Value::Int64(i) => Ok(Value::Int64(if *i < 0 { -i } else { *i })),
        Value::Uint8(b) => Ok(Value::Uint8(*b)),
        other => Err(format!(
            "invalid argument for abs (type {})",
            dynamic_name(other)
        )),
    }
}

fn round_like(name: &str, value: &Value, op: fn(f64) -> f64) -> RunResult<Value> {
    match value {
        Value::Float(f) => Ok(Value::Float(op(*f))),
        Value::Int(i) | Value::Int64(i) => Ok(Value::Float(*i as f64)),
        Value::Uint8(b) => Ok(Value::Float(*b as f64)),
        other => Err(format!(
            "invalid argument for {name} (type {})",
            dynamic_name(other)
        )),
    }
}

fn builtin_ceil(value: &Value) -> RunResult<Value> {
    round_like("ceil", value, f64::ceil)
}

fn builtin_floor(value: &Value) -> RunResult<Value> {
    round_like("floor", value, f64::floor)
}

/// Go's `math.Round` rounds half away from zero.
fn go_round(f: f64) -> f64 {
    if f.is_nan() || f.is_infinite() {
        return f;
    }
    if f >= 0.0 {
        (f + 0.5).floor()
    } else {
        (f - 0.5).ceil()
    }
}

fn builtin_round(value: &Value) -> RunResult<Value> {
    round_like("round", value, go_round)
}

fn builtin_int(value: &Value) -> RunResult<Value> {
    match value {
        Value::Float(f) => Ok(Value::Int(runtime::go_float_to_int(*f))),
        Value::Int(i) | Value::Int64(i) => Ok(Value::Int(*i)),
        Value::Uint8(b) => Ok(Value::Int(*b as i64)),
        Value::Str(s) => match crate::govalue::parse_go_int(s) {
            Ok(i) => Ok(Value::Int(i)),
            Err(_) => Err(format!("invalid operation: int({s})")),
        },
        Value::Month(m) | Value::Weekday(m) => Ok(Value::Int(*m)),
        Value::Duration(d) => Ok(Value::Int(*d)),
        other => Err(format!("invalid operation: int({})", dynamic_name(other))),
    }
}

fn builtin_float(value: &Value) -> RunResult<Value> {
    match value {
        Value::Float(f) => Ok(Value::Float(*f)),
        Value::Int(i) | Value::Int64(i) => Ok(Value::Float(*i as f64)),
        Value::Uint8(b) => Ok(Value::Float(*b as f64)),
        Value::Str(s) => match crate::govalue::parse_go_float(s) {
            Ok(f) => Ok(Value::Float(f)),
            Err(_) => Err(format!("invalid operation: float({s})")),
        },
        other => Err(format!("invalid operation: float({})", dynamic_name(other))),
    }
}

fn builtin_string(value: &Value) -> RunResult<Value> {
    Ok(Value::string(value.format()))
}

/// `unicode.ToUpper`, which is the simple (one rune) case mapping. Rust's
/// `to_uppercase` applies the full mapping, which expands some runes.
fn simple_upper(c: char) -> char {
    let mut mapped = c.to_uppercase();
    match (mapped.next(), mapped.next()) {
        (Some(upper), None) => upper,
        _ => c,
    }
}

/// `unicode.ToLower`. The only rune with a multi-rune full lowercase mapping
/// is U+0130, whose simple mapping is the first rune of that expansion.
fn simple_lower(c: char) -> char {
    c.to_lowercase().next().unwrap_or(c)
}

fn builtin_upper(value: &Value) -> RunResult<Value> {
    let text = value
        .as_str()
        .ok_or_else(|| conversion_error(value, "string"))?;
    Ok(Value::string(
        text.chars().map(simple_upper).collect::<String>(),
    ))
}

fn builtin_lower(value: &Value) -> RunResult<Value> {
    let text = value
        .as_str()
        .ok_or_else(|| conversion_error(value, "string"))?;
    Ok(Value::string(
        text.chars().map(simple_lower).collect::<String>(),
    ))
}

fn builtin_trim(args: &[Value]) -> RunResult<Value> {
    match args.len() {
        1 => Ok(Value::string(arg_string(args, 0)?.trim().to_string())),
        2 => {
            let s = arg_string(args, 0)?;
            let cutset: Vec<char> = arg_string(args, 1)?.chars().collect();
            Ok(Value::string(
                s.trim_matches(|c| cutset.contains(&c)).to_string(),
            ))
        }
        n => Err(format!(
            "invalid number of arguments for trim (expected 1 or 2, got {n})"
        )),
    }
}

fn builtin_trim_prefix(args: &[Value]) -> RunResult<Value> {
    let s = arg_string(args, 0)?;
    let prefix = if args.len() == 2 {
        arg_string(args, 1)?
    } else {
        " "
    };
    Ok(Value::string(
        s.strip_prefix(prefix).unwrap_or(s).to_string(),
    ))
}

fn builtin_trim_suffix(args: &[Value]) -> RunResult<Value> {
    let s = arg_string(args, 0)?;
    let suffix = if args.len() == 2 {
        arg_string(args, 1)?
    } else {
        " "
    };
    Ok(Value::string(
        s.strip_suffix(suffix).unwrap_or(s).to_string(),
    ))
}

/// `strings.Split`
fn go_split(s: &str, sep: &str) -> Vec<String> {
    if sep.is_empty() {
        return s.chars().map(|c| c.to_string()).collect();
    }
    s.split(sep).map(|part| part.to_string()).collect()
}

/// `strings.SplitN`
fn go_split_n(s: &str, sep: &str, n: i64) -> Vec<String> {
    if n == 0 {
        return Vec::new();
    }
    if n < 0 {
        return go_split(s, sep);
    }
    if sep.is_empty() {
        let mut parts: Vec<String> = Vec::new();
        let chars: Vec<char> = s.chars().collect();
        let limit = (n as usize).saturating_sub(1).min(chars.len());
        for c in &chars[..limit] {
            parts.push(c.to_string());
        }
        if limit < chars.len() {
            parts.push(chars[limit..].iter().collect());
        }
        return parts;
    }
    s.splitn(n as usize, sep)
        .map(|part| part.to_string())
        .collect()
}

/// `strings.SplitAfter`
fn go_split_after(s: &str, sep: &str) -> Vec<String> {
    if sep.is_empty() {
        return go_split(s, sep);
    }
    let mut parts = Vec::new();
    let mut rest = s;
    while let Some(index) = rest.find(sep) {
        let end = index + sep.len();
        parts.push(rest[..end].to_string());
        rest = &rest[end..];
    }
    parts.push(rest.to_string());
    parts
}

/// `strings.SplitAfterN`
fn go_split_after_n(s: &str, sep: &str, n: i64) -> Vec<String> {
    if n == 0 {
        return Vec::new();
    }
    if n < 0 {
        return go_split_after(s, sep);
    }
    if sep.is_empty() {
        return go_split_n(s, sep, n);
    }
    let mut parts = Vec::new();
    let mut rest = s;
    while parts.len() + 1 < n as usize {
        match rest.find(sep) {
            Some(index) => {
                let end = index + sep.len();
                parts.push(rest[..end].to_string());
                rest = &rest[end..];
            }
            None => break,
        }
    }
    parts.push(rest.to_string());
    parts
}

fn builtin_split(args: &[Value]) -> RunResult<Value> {
    match args.len() {
        2 => Ok(Value::StrArray(Rc::new(go_split(
            arg_string(args, 0)?,
            arg_string(args, 1)?,
        )))),
        3 => {
            let s = arg_string(args, 0)?.to_string();
            let sep = arg_string(args, 1)?.to_string();
            let n = runtime::to_int(arg_at(args, 2))?;
            Ok(Value::StrArray(Rc::new(go_split_n(&s, &sep, n))))
        }
        n => Err(format!(
            "invalid number of arguments for split (expected 2 or 3, got {n})"
        )),
    }
}

fn builtin_split_after(args: &[Value]) -> RunResult<Value> {
    match args.len() {
        2 => Ok(Value::StrArray(Rc::new(go_split_after(
            arg_string(args, 0)?,
            arg_string(args, 1)?,
        )))),
        3 => {
            let s = arg_string(args, 0)?.to_string();
            let sep = arg_string(args, 1)?.to_string();
            let n = runtime::to_int(arg_at(args, 2))?;
            Ok(Value::StrArray(Rc::new(go_split_after_n(&s, &sep, n))))
        }
        n => Err(format!(
            "invalid number of arguments for splitAfter (expected 2 or 3, got {n})"
        )),
    }
}

/// `strings.Replace` with a count, which is unlimited when negative.
fn go_replace(s: &str, old: &str, new: &str, n: i64) -> String {
    if n == 0 {
        return s.to_string();
    }
    if old.is_empty() {
        // Go inserts `new` before each rune, and once at the end.
        let mut out = String::new();
        let mut count = 0i64;
        out.push_str(new);
        count += 1;
        for c in s.chars() {
            out.push(c);
            if n < 0 || count < n {
                out.push_str(new);
                count += 1;
            }
        }
        return out;
    }
    if n < 0 {
        return s.replace(old, new);
    }
    s.replacen(old, new, n as usize)
}

fn builtin_replace(args: &[Value]) -> RunResult<Value> {
    match args.len() {
        4 => {
            let s = arg_string(args, 0)?.to_string();
            let old = arg_string(args, 1)?.to_string();
            let new = arg_string(args, 2)?.to_string();
            let n = runtime::to_int(arg_at(args, 3))?;
            Ok(Value::string(go_replace(&s, &old, &new, n)))
        }
        3 => {
            let s = arg_string(args, 0)?.to_string();
            let old = arg_string(args, 1)?.to_string();
            let new = arg_string(args, 2)?.to_string();
            Ok(Value::string(go_replace(&s, &old, &new, -1)))
        }
        n => Err(format!(
            "invalid number of arguments for replace (expected 3 or 4, got {n})"
        )),
    }
}

fn builtin_repeat(args: &[Value]) -> RunResult<(Value, u64)> {
    let s = arg_string(args, 0)?.to_string();
    let n = runtime::to_int(arg_at(args, 1))?;
    if n < 0 {
        return Err(format!(
            "invalid argument for repeat (expected positive integer, got {n})"
        ));
    }
    if n > 1_000_000 {
        return Err("memory budget exceeded".to_string());
    }
    let used = (s.len() as u64).saturating_mul(n as u64);
    Ok((Value::string(s.repeat(n as usize)), used))
}

fn builtin_join(args: &[Value]) -> RunResult<Value> {
    let glue = if args.len() == 2 {
        arg_string(args, 1)?.to_string()
    } else {
        String::new()
    };
    match arg_at(args, 0) {
        Value::StrArray(items) => Ok(Value::string(items.join(&glue))),
        Value::Array(items) => {
            let mut parts = Vec::with_capacity(items.len());
            for item in items.iter() {
                parts.push(
                    item.as_str()
                        .ok_or_else(|| conversion_error(item, "string"))?
                        .to_string(),
                );
            }
            Ok(Value::string(parts.join(&glue)))
        }
        other => Err(format!(
            "invalid argument for join (type {})",
            dynamic_name(other)
        )),
    }
}

fn builtin_index_of(args: &[Value]) -> RunResult<Value> {
    let s = arg_string(args, 0)?;
    let sub = arg_string(args, 1)?;
    Ok(Value::Int(match s.find(sub) {
        Some(i) => i as i64,
        None => -1,
    }))
}

fn builtin_last_index_of(args: &[Value]) -> RunResult<Value> {
    let s = arg_string(args, 0)?;
    let sub = arg_string(args, 1)?;
    Ok(Value::Int(match s.rfind(sub) {
        Some(i) => i as i64,
        None => -1,
    }))
}

fn builtin_has_prefix(args: &[Value]) -> RunResult<Value> {
    let s = arg_string(args, 0)?;
    let prefix = arg_string(args, 1)?;
    Ok(Value::Bool(s.starts_with(prefix)))
}

fn builtin_has_suffix(args: &[Value]) -> RunResult<Value> {
    let s = arg_string(args, 0)?;
    let suffix = arg_string(args, 1)?;
    Ok(Value::Bool(s.ends_with(suffix)))
}

fn is_numeric_value(value: &Value) -> bool {
    matches!(
        value,
        Value::Int(_) | Value::Int64(_) | Value::Uint8(_) | Value::Float(_)
    )
}

/// `builtin.minMax`
fn min_max(name: &str, is_max: bool, args: &[Value]) -> RunResult<Value> {
    let mut best: Option<Value> = None;
    let better = |current: &Value, candidate: &Value| -> RunResult<bool> {
        if is_max {
            runtime::less(current, candidate)
        } else {
            runtime::more(current, candidate)
        }
    };
    let consider = |candidate: &Value, best: &mut Option<Value>| -> RunResult<()> {
        let replace = match best.as_ref() {
            None => true,
            Some(current) => better(current, candidate)?,
        };
        if replace {
            *best = Some(candidate.clone());
        }
        Ok(())
    };
    for arg in args {
        if let Some(items) = arg.as_slice() {
            for item in &items {
                if is_numeric_value(item) {
                    consider(item, &mut best)?;
                } else if item.is_array() {
                    let nested = min_max(name, is_max, std::slice::from_ref(item))?;
                    if !nested.is_nil() {
                        consider(&nested, &mut best)?;
                    }
                } else {
                    return Err(format!(
                        "invalid argument for {name} (type {})",
                        dynamic_name(item)
                    ));
                }
            }
            continue;
        }
        if is_numeric_value(arg) {
            consider(arg, &mut best)?;
            continue;
        }
        if args.len() == 1 {
            return Ok(arg.clone());
        }
        return Err(format!(
            "invalid argument for {name} (type {})",
            dynamic_name(arg)
        ));
    }
    Ok(best.unwrap_or(Value::Nil))
}

fn builtin_max(args: &[Value]) -> RunResult<Value> {
    min_max("max", true, args)
}

fn builtin_min(args: &[Value]) -> RunResult<Value> {
    min_max("min", false, args)
}

/// Collects every number of the arguments, recursing into arrays.
fn collect_numbers(name: &str, args: &[Value], out: &mut Vec<f64>) -> RunResult<()> {
    for arg in args {
        if let Some(items) = arg.as_slice() {
            collect_numbers(name, &items, out)?;
            continue;
        }
        match arg {
            Value::Int(i) | Value::Int64(i) => out.push(*i as f64),
            Value::Uint8(b) => out.push(*b as f64),
            Value::Float(f) => out.push(*f),
            other => {
                return Err(format!(
                    "invalid argument for {name} (type {})",
                    dynamic_name(other)
                ))
            }
        }
    }
    Ok(())
}

fn builtin_mean(args: &[Value]) -> RunResult<Value> {
    let mut values = Vec::new();
    collect_numbers("mean", args, &mut values)?;
    if values.is_empty() {
        return Ok(Value::Float(0.0));
    }
    let total: f64 = values.iter().sum();
    Ok(Value::Float(total / values.len() as f64))
}

fn builtin_median(args: &[Value]) -> RunResult<Value> {
    let mut values = Vec::new();
    collect_numbers("median", args, &mut values)?;
    if values.is_empty() {
        return Ok(Value::Float(0.0));
    }
    values.sort_by(|a, b| a.partial_cmp(b).unwrap_or(std::cmp::Ordering::Equal));
    let n = values.len();
    if n % 2 == 1 {
        Ok(Value::Float(values[n / 2]))
    } else {
        Ok(Value::Float((values[n / 2 - 1] + values[n / 2]) / 2.0))
    }
}

fn builtin_to_json(args: &[Value]) -> RunResult<Value> {
    Ok(Value::string(gojson::marshal_indent(
        arg_at(args, 0),
        "  ",
    )?))
}

fn builtin_from_json(args: &[Value]) -> RunResult<Value> {
    gojson::unmarshal(arg_string(args, 0)?)
}

fn builtin_to_base64(args: &[Value]) -> RunResult<Value> {
    Ok(Value::string(gojson::base64_encode(
        arg_string(args, 0)?.as_bytes(),
    )))
}

fn builtin_from_base64(args: &[Value]) -> RunResult<Value> {
    let bytes = gojson::base64_decode(arg_string(args, 0)?)?;
    Ok(Value::string(String::from_utf8_lossy(&bytes).into_owned()))
}

fn builtin_now(args: &[Value]) -> RunResult<Value> {
    let now = std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)
        .map_err(|_| "time: invalid system clock".to_string())?;
    let location = match args.first() {
        None => gotime::local(),
        Some(Value::Location(loc)) => loc.clone(),
        Some(_) => {
            return Err(format!(
                "invalid number of arguments (expected 0, got {})",
                args.len()
            ))
        }
    };
    Ok(Value::Time(Rc::new(Time::from_unix(
        now.as_secs() as i64,
        now.subsec_nanos() as i64,
        location,
    ))))
}

fn builtin_duration(args: &[Value]) -> RunResult<Value> {
    Ok(Value::Duration(gotime::parse_duration(arg_string(
        args, 0,
    )?)?))
}

fn builtin_date(args: &[Value]) -> RunResult<Value> {
    let (location, args) = match args.first() {
        Some(Value::Location(loc)) => (Some(loc.clone()), &args[1..]),
        _ => (None, args),
    };
    let date = arg_string(args, 0)?.to_string();
    if args.len() == 2 {
        let layout = arg_string(args, 1)?;
        let time = gotime::parse_in_location(layout, &date, location)?;
        return Ok(Value::Time(Rc::new(time)));
    }
    if args.len() == 3 {
        let layout = arg_string(args, 1)?.to_string();
        let zone = arg_string(args, 2)?;
        let tz = gotime::load_location(zone)?;
        let time = gotime::parse_in_location(&layout, &date, Some(tz))?;
        return Ok(Value::Time(Rc::new(time)));
    }
    const LAYOUTS: [&str; 7] = [
        "2006-01-02",
        "15:04:05",
        "2006-01-02 15:04:05",
        gotime::RFC3339,
        gotime::RFC822,
        gotime::RFC850,
        gotime::RFC1123,
    ];
    for layout in LAYOUTS {
        if let Ok(time) = gotime::parse_in_location(layout, &date, location.clone()) {
            return Ok(Value::Time(Rc::new(time)));
        }
    }
    Err(format!("invalid date {date}"))
}

fn builtin_timezone(args: &[Value]) -> RunResult<Value> {
    Ok(Value::Location(gotime::load_location(arg_string(
        args, 0,
    )?)?))
}

fn builtin_first(args: &[Value]) -> RunResult<Value> {
    // Go recovers from the panic of a failed fetch and yields nil.
    Ok(runtime::fetch(arg_at(args, 0), &Value::Int(0)).unwrap_or(Value::Nil))
}

fn builtin_last(args: &[Value]) -> RunResult<Value> {
    Ok(runtime::fetch(arg_at(args, 0), &Value::Int(-1)).unwrap_or(Value::Nil))
}

/// `builtin.get`, which yields nil instead of failing.
fn builtin_get(args: &[Value]) -> RunResult<Value> {
    if args.len() < 2 {
        return Err(wrong_arg_count(2, args.len()));
    }
    let from = &args[0];
    let index = &args[1];
    if from.is_nil() {
        return Ok(Value::Nil);
    }
    if let Some(name) = index.as_str() {
        if let Some(method) = crate::methods::bind(from, name) {
            return Ok(method);
        }
    }
    if let Some(items) = from.as_slice() {
        let i = runtime::to_int(index)?;
        let l = items.len() as i64;
        let i = if i < 0 { l + i } else { i };
        if 0 <= i && i < l {
            return Ok(items[i as usize].clone());
        }
        return Ok(Value::Nil);
    }
    match from {
        Value::Str(s) => {
            let bytes = s.as_bytes();
            let i = runtime::to_int(index)?;
            let l = bytes.len() as i64;
            let i = if i < 0 { l + i } else { i };
            if 0 <= i && i < l {
                return Ok(Value::Uint8(bytes[i as usize]));
            }
            Ok(Value::Nil)
        }
        Value::Map(m) => match index.as_str() {
            Some(key) => Ok(m.get(key).cloned().unwrap_or(Value::Nil)),
            None => Ok(Value::Nil),
        },
        Value::AnyKeyMap(m) | Value::Groups(m) => Ok(m.get(index).cloned().unwrap_or(Value::Nil)),
        _ => Ok(Value::Nil),
    }
}

fn builtin_take(args: &[Value]) -> RunResult<Value> {
    if args.len() != 2 {
        return Err(wrong_arg_count(2, args.len()));
    }
    let n = match &args[1] {
        Value::Int(i) | Value::Int64(i) => *i,
        Value::Uint8(b) => *b as i64,
        other => return Err(format!("cannot take {} elements", go_kind_name(other))),
    };
    let length = match args[0].length() {
        Some(l) if args[0].is_array() => l as i64,
        _ => {
            return Err(format!("cannot take from {}", go_kind_name(&args[0])));
        }
    };
    let to = if n > length { length } else { n };
    runtime::slice(&args[0], &Value::Int(0), &Value::Int(to.max(0)))
}

/// `reflect.Kind.String` of a value, used by messages that print a kind.
fn go_kind_name(value: &Value) -> String {
    match value {
        Value::Nil => "invalid".to_string(),
        other => other.go_type().kind().name().to_string(),
    }
}

fn builtin_keys(args: &[Value]) -> RunResult<Value> {
    if args.len() != 1 {
        return Err(wrong_arg_count(1, args.len()));
    }
    match &args[0] {
        Value::Map(m) => Ok(Value::array(
            m.keys().map(|k| Value::string(k.clone())).collect(),
        )),
        Value::AnyKeyMap(m) | Value::Groups(m) => Ok(Value::array(
            m.entries().iter().map(|(k, _)| k.clone()).collect(),
        )),
        other => Err(format!("cannot get keys from {}", go_kind_name(other))),
    }
}

fn builtin_values(args: &[Value]) -> RunResult<Value> {
    if args.len() != 1 {
        return Err(wrong_arg_count(1, args.len()));
    }
    match &args[0] {
        Value::Map(m) => Ok(Value::array(m.values().cloned().collect())),
        Value::AnyKeyMap(m) | Value::Groups(m) => Ok(Value::array(
            m.entries().iter().map(|(_, v)| v.clone()).collect(),
        )),
        other => Err(format!("cannot get values from {}", go_kind_name(other))),
    }
}

fn builtin_to_pairs(args: &[Value]) -> RunResult<Value> {
    if args.len() != 1 {
        return Err(wrong_arg_count(1, args.len()));
    }
    match &args[0] {
        Value::Map(m) => Ok(Value::Pairs(Rc::new(
            m.iter()
                .map(|(k, v)| (Value::string(k.clone()), v.clone()))
                .collect(),
        ))),
        Value::AnyKeyMap(m) | Value::Groups(m) => Ok(Value::Pairs(Rc::new(m.entries().to_vec()))),
        other => Err(format!("cannot transform {} to pairs", go_kind_name(other))),
    }
}

fn builtin_from_pairs(args: &[Value]) -> RunResult<Value> {
    if args.len() != 1 {
        return Err(wrong_arg_count(1, args.len()));
    }
    let items = args[0]
        .as_slice()
        .ok_or_else(|| format!("cannot transform {} from pairs", args[0].format()))?;
    let mut map = AnyMap::new();
    for pair in items {
        let Some(parts) = pair.as_slice() else {
            return Err(format!("invalid pair {}", pair.format()));
        };
        if parts.len() != 2 {
            return Err(format!("invalid pair length {}", pair.format()));
        }
        map.insert(parts[0].clone(), parts[1].clone());
    }
    Ok(Value::AnyKeyMap(Rc::new(map)))
}

fn builtin_reverse(args: &[Value]) -> RunResult<(Value, u64)> {
    if args.len() != 1 {
        return Err(wrong_arg_count(1, args.len()));
    }
    let mut items = args[0]
        .as_slice()
        .ok_or_else(|| format!("cannot reverse {}", go_kind_name(&args[0])))?;
    items.reverse();
    let size = items.len() as u64;
    Ok((Value::array(items), size))
}

fn builtin_uniq(args: &[Value]) -> RunResult<Value> {
    if args.len() != 1 {
        return Err(wrong_arg_count(1, args.len()));
    }
    let items = args[0]
        .as_slice()
        .ok_or_else(|| format!("cannot uniq {}", go_kind_name(&args[0])))?;
    let mut out: Vec<Value> = Vec::new();
    for item in items {
        if !out.iter().any(|seen| runtime::equal(&item, seen)) {
            out.push(item);
        }
    }
    Ok(Value::array(out))
}

fn builtin_concat(args: &[Value]) -> RunResult<(Value, u64)> {
    if args.is_empty() {
        return Err("invalid number of arguments (expected at least 1, got 0)".to_string());
    }
    let mut out = Vec::new();
    let mut size = 0u64;
    for arg in args {
        let items = arg
            .as_slice()
            .ok_or_else(|| format!("cannot concat {}", go_kind_name(arg)))?;
        size += items.len() as u64;
        out.extend(items);
    }
    Ok((Value::array(out), size))
}

fn flatten(items: &[Value], depth: usize, out: &mut Vec<Value>) -> RunResult<()> {
    if depth > 10_000 {
        return Err("recursion depth exceeded".to_string());
    }
    for item in items {
        match item.as_slice() {
            Some(nested) => flatten(&nested, depth + 1, out)?,
            None => out.push(item.clone()),
        }
    }
    Ok(())
}

fn builtin_flatten(args: &[Value]) -> RunResult<(Value, u64)> {
    if args.len() != 1 {
        return Err(wrong_arg_count(1, args.len()));
    }
    let items = args[0]
        .as_slice()
        .ok_or_else(|| format!("cannot flatten {}", go_kind_name(&args[0])))?;
    let mut out = Vec::new();
    flatten(&items, 0, &mut out)?;
    let size = out.len() as u64;
    Ok((Value::array(out), size))
}

fn builtin_sort(args: &[Value]) -> RunResult<(Value, u64)> {
    if args.is_empty() || args.len() > 2 {
        return Err(format!(
            "invalid number of arguments (expected 1 or 2, got {})",
            args.len()
        ));
    }
    let mut items = match &args[0] {
        Value::Array(_) | Value::IntArray(_) | Value::StrArray(_) => {
            args[0].as_slice().unwrap_or_default()
        }
        // Go's type switch has no default, leaving the array nil.
        _ => Vec::new(),
    };
    let mut desc = false;
    if args.len() == 2 {
        let order = args[1]
            .as_str()
            .ok_or_else(|| {
                format!(
                    "sort order argument must be a string (got {})",
                    dynamic_name(&args[1])
                )
            })?
            .to_string();
        match order.as_str() {
            "asc" => desc = false,
            "desc" => desc = true,
            other => {
                return Err(format!("invalid order {other}, expected asc or desc"));
            }
        }
    }
    runtime::sort_values(&mut items, desc)?;
    let size = items.len() as u64;
    Ok((Value::array(items), size))
}

/// `builtin.toInt`
fn to_int_arg(value: &Value) -> Result<i64, String> {
    match value {
        Value::Int(i) | Value::Int64(i) => Ok(*i),
        Value::Uint8(b) => Ok(*b as i64),
        other => Err(format!(
            "cannot use {} as argument (type int)",
            dynamic_name(other)
        )),
    }
}

macro_rules! bit_function {
    ($rust_name:ident, $go_name:literal, $body:expr) => {
        fn $rust_name(args: &[Value]) -> RunResult<Value> {
            if args.len() != 2 {
                return Err(format!(
                    "invalid number of arguments for {} (expected 2, got {})",
                    $go_name,
                    args.len()
                ));
            }
            let x = to_int_arg(&args[0]).map_err(|e| format!("{e} to call {}", $go_name))?;
            let y = to_int_arg(&args[1]).map_err(|e| format!("{e} to call {}", $go_name))?;
            let f: fn(i64, i64) -> RunResult<Value> = $body;
            f(x, y)
        }
    };
}

bit_function!(builtin_bitand, "bitand", |x, y| Ok(Value::Int(x & y)));
bit_function!(builtin_bitor, "bitor", |x, y| Ok(Value::Int(x | y)));
bit_function!(builtin_bitxor, "bitxor", |x, y| Ok(Value::Int(x ^ y)));
bit_function!(builtin_bitnand, "bitnand", |x, y| Ok(Value::Int(x & !y)));
bit_function!(builtin_bitshl, "bitshl", |x, y| {
    if y < 0 {
        return Err(format!(
            "invalid operation: negative shift count {y} (type int)"
        ));
    }
    Ok(Value::Int(if y >= 64 { 0 } else { x << y }))
});
bit_function!(builtin_bitshr, "bitshr", |x, y| {
    if y < 0 {
        return Err(format!(
            "invalid operation: negative shift count {y} (type int)"
        ));
    }
    Ok(Value::Int(if y >= 64 {
        if x < 0 {
            -1
        } else {
            0
        }
    } else {
        x >> y
    }))
});
bit_function!(builtin_bitushr, "bitushr", |x, y| {
    if y < 0 {
        return Err(format!(
            "invalid operation: negative shift count {y} (type int)"
        ));
    }
    Ok(Value::Int(if y >= 64 {
        0
    } else {
        ((x as u64) >> y) as i64
    }))
});

fn builtin_bitnot(args: &[Value]) -> RunResult<Value> {
    if args.len() != 1 {
        return Err(format!(
            "invalid number of arguments for bitnot (expected 1, got {})",
            args.len()
        ));
    }
    let x = to_int_arg(&args[0]).map_err(|e| format!("{e} to call bitnot"))?;
    Ok(Value::Int(!x))
}

// ---------------------------------------------------------------------------
// The table
// ---------------------------------------------------------------------------

fn predicate(name: &'static str, signature: Type) -> Function {
    Function {
        name,
        imp: Imp::Predicate,
        types: vec![signature],
        validate: None,
        deref: None,
    }
}

fn fast(name: &'static str, imp: fn(&Value) -> RunResult<Value>, types: Vec<Type>) -> Function {
    Function {
        name,
        imp: Imp::Fast(imp),
        types,
        validate: None,
        deref: None,
    }
}

fn fast_validated(
    name: &'static str,
    imp: fn(&Value) -> RunResult<Value>,
    validate: Validate,
) -> Function {
    Function {
        name,
        imp: Imp::Fast(imp),
        types: Vec::new(),
        validate: Some(validate),
        deref: None,
    }
}

fn func(name: &'static str, imp: fn(&[Value]) -> RunResult<Value>, types: Vec<Type>) -> Function {
    Function {
        name,
        imp: Imp::Func(imp),
        types,
        validate: None,
        deref: None,
    }
}

fn func_validated(
    name: &'static str,
    imp: fn(&[Value]) -> RunResult<Value>,
    validate: Validate,
) -> Function {
    Function {
        name,
        imp: Imp::Func(imp),
        types: Vec::new(),
        validate: Some(validate),
        deref: None,
    }
}

fn safe(
    name: &'static str,
    imp: fn(&[Value]) -> RunResult<(Value, u64)>,
    types: Vec<Type>,
) -> Function {
    Function {
        name,
        imp: Imp::Safe(imp),
        types,
        validate: None,
        deref: None,
    }
}

fn safe_validated(
    name: &'static str,
    imp: fn(&[Value]) -> RunResult<(Value, u64)>,
    validate: Validate,
) -> Function {
    Function {
        name,
        imp: Imp::Safe(imp),
        types: Vec::new(),
        validate: Some(validate),
        deref: None,
    }
}

fn bit_fn(name: &'static str, imp: fn(&[Value]) -> RunResult<Value>) -> Function {
    func(
        name,
        imp,
        vec![Type::func(vec![Type::Int, Type::Int], vec![Type::Int])],
    )
}

fn build_all() -> Vec<Function> {
    let any = Type::Any;
    let string = Type::Str;
    let int = Type::Int;
    let array = Type::any_slice();
    let strings = Type::slice_of(Type::Str);
    let bool_predicate = Type::func(vec![any.clone()], vec![Type::Bool]);
    let any_predicate = Type::func(vec![any.clone()], vec![any.clone()]);

    vec![
        predicate(
            "all",
            Type::func(
                vec![array.clone(), bool_predicate.clone()],
                vec![Type::Bool],
            ),
        ),
        predicate(
            "none",
            Type::func(
                vec![array.clone(), bool_predicate.clone()],
                vec![Type::Bool],
            ),
        ),
        predicate(
            "any",
            Type::func(
                vec![array.clone(), bool_predicate.clone()],
                vec![Type::Bool],
            ),
        ),
        predicate(
            "one",
            Type::func(
                vec![array.clone(), bool_predicate.clone()],
                vec![Type::Bool],
            ),
        ),
        predicate(
            "filter",
            Type::func(
                vec![array.clone(), bool_predicate.clone()],
                vec![array.clone()],
            ),
        ),
        predicate(
            "map",
            Type::func(
                vec![array.clone(), any_predicate.clone()],
                vec![array.clone()],
            ),
        ),
        predicate(
            "find",
            Type::func(
                vec![array.clone(), bool_predicate.clone()],
                vec![any.clone()],
            ),
        ),
        predicate(
            "findIndex",
            Type::func(
                vec![array.clone(), bool_predicate.clone()],
                vec![int.clone()],
            ),
        ),
        predicate(
            "findLast",
            Type::func(
                vec![array.clone(), bool_predicate.clone()],
                vec![any.clone()],
            ),
        ),
        predicate(
            "findLastIndex",
            Type::func(
                vec![array.clone(), bool_predicate.clone()],
                vec![int.clone()],
            ),
        ),
        predicate(
            "count",
            Type::func(
                vec![array.clone(), bool_predicate.clone()],
                vec![int.clone()],
            ),
        ),
        predicate(
            "sum",
            Type::func(
                vec![array.clone(), bool_predicate.clone()],
                vec![int.clone()],
            ),
        ),
        predicate(
            "groupBy",
            Type::func(
                vec![array.clone(), any_predicate.clone()],
                vec![Type::map_of(any.clone(), array.clone())],
            ),
        ),
        predicate(
            "sortBy",
            Type::func(
                vec![array.clone(), bool_predicate.clone(), string.clone()],
                vec![array.clone()],
            ),
        ),
        predicate(
            "reduce",
            Type::func(
                vec![
                    array.clone(),
                    Type::func(vec![any.clone(), any.clone()], vec![any.clone()]),
                    any.clone(),
                ],
                vec![any.clone()],
            ),
        ),
        fast_validated("len", builtin_len, validate_len),
        fast(
            "type",
            builtin_type,
            vec![Type::func(vec![any.clone()], vec![string.clone()])],
        ),
        fast_validated("abs", builtin_abs, validate_abs),
        fast_validated("ceil", builtin_ceil, validate_ceil),
        fast_validated("floor", builtin_floor, validate_floor),
        fast_validated("round", builtin_round, validate_round_fn),
        fast_validated("int", builtin_int, validate_int),
        fast_validated("float", builtin_float, validate_float),
        fast(
            "string",
            builtin_string,
            vec![Type::func(vec![any.clone()], vec![string.clone()])],
        ),
        func(
            "trim",
            builtin_trim,
            vec![
                Type::func(vec![string.clone()], vec![string.clone()]),
                Type::func(vec![string.clone(), string.clone()], vec![string.clone()]),
            ],
        ),
        func(
            "trimPrefix",
            builtin_trim_prefix,
            vec![
                Type::func(vec![string.clone(), string.clone()], vec![string.clone()]),
                Type::func(vec![string.clone()], vec![string.clone()]),
            ],
        ),
        func(
            "trimSuffix",
            builtin_trim_suffix,
            vec![
                Type::func(vec![string.clone(), string.clone()], vec![string.clone()]),
                Type::func(vec![string.clone()], vec![string.clone()]),
            ],
        ),
        fast(
            "upper",
            builtin_upper,
            vec![Type::func(vec![string.clone()], vec![string.clone()])],
        ),
        fast(
            "lower",
            builtin_lower,
            vec![Type::func(vec![string.clone()], vec![string.clone()])],
        ),
        func(
            "split",
            builtin_split,
            vec![
                Type::func(vec![string.clone(), string.clone()], vec![strings.clone()]),
                Type::func(
                    vec![string.clone(), string.clone(), int.clone()],
                    vec![strings.clone()],
                ),
            ],
        ),
        func(
            "splitAfter",
            builtin_split_after,
            vec![
                Type::func(vec![string.clone(), string.clone()], vec![strings.clone()]),
                Type::func(
                    vec![string.clone(), string.clone(), int.clone()],
                    vec![strings.clone()],
                ),
            ],
        ),
        func(
            "replace",
            builtin_replace,
            vec![
                Type::func(
                    vec![string.clone(), string.clone(), string.clone(), int.clone()],
                    vec![string.clone()],
                ),
                Type::func(
                    vec![string.clone(), string.clone(), string.clone()],
                    vec![string.clone()],
                ),
            ],
        ),
        safe(
            "repeat",
            builtin_repeat,
            vec![Type::func(
                vec![string.clone(), int.clone()],
                vec![string.clone()],
            )],
        ),
        func(
            "join",
            builtin_join,
            vec![
                Type::func(vec![strings.clone(), string.clone()], vec![string.clone()]),
                Type::func(vec![array.clone(), string.clone()], vec![string.clone()]),
                Type::func(vec![array.clone()], vec![string.clone()]),
                Type::func(vec![strings.clone(), string.clone()], vec![string.clone()]),
                Type::func(vec![strings.clone()], vec![string.clone()]),
            ],
        ),
        func(
            "indexOf",
            builtin_index_of,
            vec![Type::func(
                vec![string.clone(), string.clone()],
                vec![int.clone()],
            )],
        ),
        func(
            "lastIndexOf",
            builtin_last_index_of,
            vec![Type::func(
                vec![string.clone(), string.clone()],
                vec![int.clone()],
            )],
        ),
        func(
            "hasPrefix",
            builtin_has_prefix,
            vec![Type::func(
                vec![string.clone(), string.clone()],
                vec![Type::Bool],
            )],
        ),
        func(
            "hasSuffix",
            builtin_has_suffix,
            vec![Type::func(
                vec![string.clone(), string.clone()],
                vec![Type::Bool],
            )],
        ),
        func_validated("max", builtin_max, validate_max),
        func_validated("min", builtin_min, validate_min),
        func_validated("mean", builtin_mean, validate_mean),
        func_validated("median", builtin_median, validate_median),
        func(
            "toJSON",
            builtin_to_json,
            vec![Type::func(vec![any.clone()], vec![string.clone()])],
        ),
        func(
            "fromJSON",
            builtin_from_json,
            vec![Type::func(vec![string.clone()], vec![any.clone()])],
        ),
        func(
            "toBase64",
            builtin_to_base64,
            vec![Type::func(vec![string.clone()], vec![string.clone()])],
        ),
        func(
            "fromBase64",
            builtin_from_base64,
            vec![Type::func(vec![string.clone()], vec![string.clone()])],
        ),
        Function {
            name: "now",
            imp: Imp::Func(builtin_now),
            types: Vec::new(),
            validate: Some(validate_now),
            deref: Some(deref_now),
        },
        func(
            "duration",
            builtin_duration,
            vec![Type::func(
                vec![string.clone()],
                vec![Type::Duration, Type::Error],
            )],
        ),
        Function {
            name: "date",
            imp: Imp::Func(builtin_date),
            types: Vec::new(),
            validate: Some(validate_date),
            deref: Some(deref_date),
        },
        func(
            "timezone",
            builtin_timezone,
            vec![Type::func(
                vec![string.clone()],
                vec![Type::ptr_to(Type::Location), Type::Error],
            )],
        ),
        func_validated("first", builtin_first, validate_first),
        func_validated("last", builtin_last, validate_last),
        func("get", builtin_get, Vec::new()),
        func_validated("take", builtin_take, validate_take),
        func_validated("keys", builtin_keys, validate_keys),
        func_validated("values", builtin_values, validate_values),
        func_validated("toPairs", builtin_to_pairs, validate_to_pairs),
        func_validated("fromPairs", builtin_from_pairs, validate_from_pairs),
        safe_validated("reverse", builtin_reverse, validate_reverse),
        func_validated("uniq", builtin_uniq, validate_uniq),
        safe_validated("concat", builtin_concat, validate_concat),
        safe_validated("flatten", builtin_flatten, validate_flatten),
        safe(
            "sort",
            builtin_sort,
            vec![
                Type::func(vec![array.clone(), string.clone()], vec![array.clone()]),
                Type::func(
                    vec![Type::slice_of(int.clone()), string.clone()],
                    vec![array.clone()],
                ),
                Type::func(
                    vec![Type::slice_of(Type::Float64), string.clone()],
                    vec![array.clone()],
                ),
                Type::func(vec![strings.clone(), string.clone()], vec![array.clone()]),
                Type::func(vec![array.clone()], vec![array.clone()]),
                Type::func(vec![Type::slice_of(Type::Float64)], vec![array.clone()]),
                Type::func(vec![strings.clone()], vec![array.clone()]),
                Type::func(vec![Type::slice_of(int.clone())], vec![array.clone()]),
            ],
        ),
        bit_fn("bitand", builtin_bitand),
        bit_fn("bitor", builtin_bitor),
        bit_fn("bitxor", builtin_bitxor),
        bit_fn("bitnand", builtin_bitnand),
        bit_fn("bitshl", builtin_bitshl),
        bit_fn("bitshr", builtin_bitshr),
        bit_fn("bitushr", builtin_bitushr),
        func(
            "bitnot",
            builtin_bitnot,
            vec![Type::func(vec![int.clone()], vec![int.clone()])],
        ),
    ]
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn every_builtin_has_a_unique_name() {
        let mut names = names();
        let count = names.len();
        names.sort_unstable();
        names.dedup();
        assert_eq!(names.len(), count);
    }

    #[test]
    fn len_counts_runes_for_strings() {
        assert!(matches!(
            builtin_len(&Value::string("héllo")),
            Ok(Value::Int(5))
        ));
    }

    #[test]
    fn split_matches_go() {
        assert_eq!(go_split("a,b", ","), vec!["a", "b"]);
        assert_eq!(go_split("abc", ""), vec!["a", "b", "c"]);
        assert_eq!(go_split_n("a,b,c", ",", 2), vec!["a", "b,c"]);
        assert_eq!(go_split_after("a,b", ","), vec!["a,", "b"]);
    }

    #[test]
    fn replace_handles_empty_old() {
        assert_eq!(go_replace("ab", "", "-", -1), "-a-b-");
        assert_eq!(go_replace("ab", "", "-", 1), "-ab");
    }
}
