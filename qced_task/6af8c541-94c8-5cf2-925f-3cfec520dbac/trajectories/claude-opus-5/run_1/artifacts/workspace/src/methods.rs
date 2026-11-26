//! Calling the methods that the values produced by the language carry:
//! `time.Time`, `time.Duration`, `*time.Location`, `time.Month` and
//! `time.Weekday`.

use std::rc::Rc;

use crate::gotime::{self, Time};
use crate::govalue::{BoundMethod, Value};
use crate::runtime::RunResult;
use crate::types::{FuncType, Type};

/// Binds a method of the value, like `reflect.Value.MethodByName`.
pub fn bind(receiver: &Value, name: &str) -> Option<Value> {
    let typ = receiver.go_type();
    let method = typ.method_by_name(name)?;
    let signature = method.typ.func_type()?;
    let bound = Type::Func(std::sync::Arc::new(FuncType {
        ins: signature.ins[1..].to_vec(),
        outs: signature.outs.clone(),
        variadic: signature.variadic,
    }));
    Some(Value::Method(Rc::new(BoundMethod {
        receiver: receiver.clone(),
        name: method.name,
        typ: bound,
    })))
}

/// Calls a bound method with already evaluated arguments.
pub fn call(method: &BoundMethod, args: &[Value]) -> RunResult<Value> {
    let signature = method
        .typ
        .func_type()
        .ok_or_else(|| "invalid operation: cannot call non-function".to_string())?;
    if args.len() != signature.ins.len() {
        return Err(format!(
            "invalid number of arguments: expected {}, got {}",
            signature.ins.len(),
            args.len()
        ));
    }
    let mut coerced = Vec::with_capacity(args.len());
    for (arg, want) in args.iter().zip(signature.ins.iter()) {
        coerced.push(coerce(arg, want)?);
    }
    match &method.receiver {
        Value::Time(t) => call_time(t, method.name, &coerced),
        Value::Duration(d) => call_duration(*d, method.name, &coerced),
        Value::Month(m) => Ok(Value::string(gotime::month_name(*m))),
        Value::Weekday(d) => Ok(Value::string(gotime::weekday_name(*d))),
        Value::Location(l) => Ok(Value::string(l.to_go_string())),
        other => Err(format!(
            "cannot fetch {} from {}",
            method.name,
            other.type_name()
        )),
    }
}

/// Adapts an argument to the declared parameter type, like `reflect.Value`
/// conversion does when a call is made.
fn coerce(arg: &Value, want: &Type) -> RunResult<Value> {
    if matches!(arg, Value::Nil) {
        // Go passes the zero value of the parameter type.
        return Ok(match want {
            Type::Str => Value::string(String::new()),
            Type::Int => Value::Int(0),
            Type::Int64 => Value::Int64(0),
            Type::Duration => Value::Duration(0),
            Type::Float64 => Value::Float(0.0),
            Type::Bool => Value::Bool(false),
            Type::Time => Value::Time(Rc::new(Time::zero())),
            Type::Ptr(_) => Value::Nil,
            _ => Value::Nil,
        });
    }
    let got = arg.go_type();
    if got == *want || matches!(want, Type::Any) {
        return Ok(arg.clone());
    }
    Err(format!("reflect: Call using {got} as type {want}"))
}

fn want_time(args: &[Value], index: usize) -> RunResult<Rc<Time>> {
    match args.get(index) {
        Some(Value::Time(t)) => Ok(t.clone()),
        _ => Err("reflect: Call using interface {} as type time.Time".to_string()),
    }
}

fn want_int(args: &[Value], index: usize) -> RunResult<i64> {
    match args.get(index) {
        Some(Value::Int(i)) | Some(Value::Int64(i)) => Ok(*i),
        _ => Err("reflect: Call using interface {} as type int".to_string()),
    }
}

fn want_duration(args: &[Value], index: usize) -> RunResult<i64> {
    match args.get(index) {
        Some(Value::Duration(d)) => Ok(*d),
        _ => Err("reflect: Call using interface {} as type time.Duration".to_string()),
    }
}

fn want_string(args: &[Value], index: usize) -> RunResult<String> {
    match args.get(index) {
        Some(Value::Str(s)) => Ok(s.as_ref().clone()),
        _ => Err("reflect: Call using interface {} as type string".to_string()),
    }
}

fn want_bytes(args: &[Value], index: usize) -> RunResult<Vec<u8>> {
    match args.get(index) {
        Some(Value::Bytes(b)) => Ok(b.as_ref().clone()),
        Some(Value::Nil) => Ok(Vec::new()),
        _ => Err("reflect: Call using interface {} as type []uint8".to_string()),
    }
}

const RFC3339_NANO: &str = "2006-01-02T15:04:05.999999999Z07:00";

fn call_time(t: &Rc<Time>, name: &str, args: &[Value]) -> RunResult<Value> {
    let time = |t: Time| Ok(Value::Time(Rc::new(t)));
    match name {
        "Add" => time(t.add(want_duration(args, 0)?)),
        "AddDate" => time(t.add_date(want_int(args, 0)?, want_int(args, 1)?, want_int(args, 2)?)),
        "After" => Ok(Value::Bool(t.after(&*want_time(args, 0)?))),
        "Before" => Ok(Value::Bool(t.before(&*want_time(args, 0)?))),
        "Compare" => {
            let other = want_time(args, 0)?;
            Ok(Value::Int(match t.cmp_instant(&other) {
                std::cmp::Ordering::Less => -1,
                std::cmp::Ordering::Equal => 0,
                std::cmp::Ordering::Greater => 1,
            }))
        }
        "Equal" => Ok(Value::Bool(t.equal(&*want_time(args, 0)?))),
        "Clock" => Ok(Value::Int(t.clock().0)),
        "Date" => Ok(Value::Int(t.ymd().0)),
        "Day" => Ok(Value::Int(t.day())),
        "Hour" => Ok(Value::Int(t.hour())),
        "Minute" => Ok(Value::Int(t.minute())),
        "Second" => Ok(Value::Int(t.second())),
        "Nanosecond" => Ok(Value::Int(t.nanosecond())),
        "Year" => Ok(Value::Int(t.year())),
        "YearDay" => Ok(Value::Int(t.year_day())),
        "ISOWeek" => Ok(Value::Int(t.iso_week().0)),
        "Month" => Ok(Value::Month(t.month())),
        "Weekday" => Ok(Value::Weekday(t.weekday())),
        "Format" => Ok(Value::string(t.format(&want_string(args, 0)?))),
        "AppendFormat" => {
            let mut bytes = want_bytes(args, 0)?;
            bytes.extend_from_slice(t.format(&want_string(args, 1)?).as_bytes());
            Ok(Value::Bytes(Rc::new(bytes)))
        }
        "GoString" => Ok(Value::string(t.go_syntax())),
        "String" => Ok(Value::string(t.to_go_string())),
        "In" => match args.first() {
            Some(Value::Location(loc)) => time(t.in_location(loc.clone())),
            Some(Value::Nil) => Err("time: missing Location in call to Time.In".to_string()),
            _ => Err("reflect: Call using interface {} as type *time.Location".to_string()),
        },
        "IsDST" => Ok(Value::Bool(t.is_dst())),
        "IsZero" => Ok(Value::Bool(t.is_zero())),
        "Local" => time(t.local()),
        "UTC" => time(t.utc()),
        "Location" => Ok(Value::Location(t.location())),
        "Round" => time(t.round(want_duration(args, 0)?)),
        "Truncate" => time(t.truncate(want_duration(args, 0)?)),
        "Sub" => Ok(Value::Duration(t.sub(&*want_time(args, 0)?))),
        "Unix" => Ok(Value::Int64(t.unix())),
        "UnixMicro" => Ok(Value::Int64(t.unix_micro())),
        "UnixMilli" => Ok(Value::Int64(t.unix_milli())),
        "UnixNano" => Ok(Value::Int64(t.unix_nano())),
        "Zone" => Ok(Value::string(t.zone().0)),
        "ZoneBounds" => match t.zone_bounds().0 {
            Some(start) => time(start),
            None => time(Time::zero()),
        },
        "MarshalJSON" => {
            let text = marshal_rfc3339(t, "Time.MarshalJSON")?;
            Ok(Value::Bytes(Rc::new(format!("\"{text}\"").into_bytes())))
        }
        "MarshalText" => {
            let text = marshal_rfc3339(t, "Time.MarshalText")?;
            Ok(Value::Bytes(Rc::new(text.into_bytes())))
        }
        "AppendText" => {
            let mut bytes = want_bytes(args, 0)?;
            bytes.extend_from_slice(marshal_rfc3339(t, "Time.AppendText")?.as_bytes());
            Ok(Value::Bytes(Rc::new(bytes)))
        }
        "MarshalBinary" | "GobEncode" => Ok(Value::Bytes(Rc::new(marshal_binary(t, name)?))),
        "AppendBinary" => {
            let mut bytes = want_bytes(args, 0)?;
            bytes.extend_from_slice(&marshal_binary(t, "Time.AppendBinary")?);
            Ok(Value::Bytes(Rc::new(bytes)))
        }
        other => Err(format!("cannot fetch {other} from time.Time")),
    }
}

fn marshal_rfc3339(t: &Time, who: &str) -> RunResult<String> {
    let year = t.year();
    if !(0..=9999).contains(&year) {
        return Err(format!("{who}: year outside of range [0,9999]"));
    }
    Ok(t.format(RFC3339_NANO))
}

fn marshal_binary(t: &Time, who: &str) -> RunResult<Vec<u8>> {
    let mut version = 1u8;
    let mut offset_sec = 0i8;
    let offset_min: i16;
    if t.location().name() == "UTC" {
        offset_min = -1;
    } else {
        let (_, offset) = t.zone();
        let mut offset = offset;
        if offset % 60 != 0 {
            version = 2;
            offset_sec = (offset % 60) as i8;
        }
        offset /= 60;
        if offset < -32768 || offset == -1 || offset > 32767 {
            return Err(format!("{who}: unexpected zone offset"));
        }
        offset_min = offset as i16;
    }
    let sec = t.unix() + 62_135_596_800;
    let nsec = t.nanosecond() as i32;
    let mut out = Vec::with_capacity(16);
    out.push(version);
    out.extend_from_slice(&sec.to_be_bytes());
    out.extend_from_slice(&nsec.to_be_bytes());
    out.extend_from_slice(&offset_min.to_be_bytes());
    if version == 2 {
        out.push(offset_sec as u8);
    }
    Ok(out)
}

fn call_duration(d: i64, name: &str, args: &[Value]) -> RunResult<Value> {
    match name {
        "Abs" => Ok(Value::Duration(if d == i64::MIN {
            i64::MAX
        } else {
            d.abs()
        })),
        "Hours" => Ok(Value::Float(duration_unit(d, 3_600_000_000_000))),
        "Minutes" => Ok(Value::Float(duration_unit(d, 60_000_000_000))),
        "Seconds" => Ok(Value::Float(duration_unit(d, 1_000_000_000))),
        "Milliseconds" => Ok(Value::Int64(d / 1_000_000)),
        "Microseconds" => Ok(Value::Int64(d / 1_000)),
        "Nanoseconds" => Ok(Value::Int64(d)),
        "String" => Ok(Value::string(gotime::duration_string(d))),
        "Round" => {
            let m = want_duration(args, 0)?;
            Ok(Value::Duration(round_duration(d, m)))
        }
        "Truncate" => {
            let m = want_duration(args, 0)?;
            Ok(Value::Duration(if m <= 0 { d } else { d - d % m }))
        }
        other => Err(format!("cannot fetch {other} from time.Duration")),
    }
}

/// Go splits the division so that the fractional part keeps full precision.
fn duration_unit(d: i64, unit: i64) -> f64 {
    let whole = d / unit;
    let frac = d % unit;
    whole as f64 + frac as f64 / unit as f64
}

fn round_duration(d: i64, m: i64) -> i64 {
    if m <= 0 {
        return d;
    }
    let r = d % m;
    if d < 0 {
        let r = -r;
        if r + r < m {
            return d + r;
        }
        return match d - m + r {
            d1 if d1 < d => d1,
            _ => i64::MIN,
        };
    }
    if r + r < m {
        return d - r;
    }
    match d + m - r {
        d1 if d1 > d => d1,
        _ => i64::MAX,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn binds_and_calls_time_methods() {
        let t = Rc::new(gotime::parse("2006-01-02", "2024-03-05").expect("parse"));
        let bound = bind(&Value::Time(t), "Year").expect("bind");
        let Value::Method(method) = bound else {
            panic!("expected a method value");
        };
        assert_eq!(method.typ.to_string(), "func() int");
        assert!(matches!(call(&method, &[]), Ok(Value::Int(2024))));
    }

    #[test]
    fn duration_methods_match_go() {
        let d = Value::Duration(90 * gotime::SECOND);
        let Value::Method(method) = bind(&d, "Minutes").expect("bind") else {
            panic!("expected a method value");
        };
        assert!(matches!(call(&method, &[]), Ok(Value::Float(f)) if f == 1.5));
    }
}
