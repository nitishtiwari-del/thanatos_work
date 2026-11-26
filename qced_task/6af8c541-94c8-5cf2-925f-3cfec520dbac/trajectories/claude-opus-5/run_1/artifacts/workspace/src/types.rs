//! A model of the subset of Go's `reflect.Type` that the expression language
//! can observe. Type names, kinds, assignability and method sets must match
//! Go exactly, because they appear in type checker messages and in the output
//! of the `-check` flag.

use std::fmt;
use std::sync::Arc;
use std::sync::OnceLock;

/// Mirrors `reflect.Kind`.
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq, Hash)]
pub enum Kind {
    #[default]
    Invalid,
    Bool,
    Int,
    Int8,
    Int16,
    Int32,
    Int64,
    Uint,
    Uint8,
    Uint16,
    Uint32,
    Uint64,
    Uintptr,
    Float32,
    Float64,
    Complex64,
    Complex128,
    Array,
    Chan,
    Func,
    Interface,
    Map,
    Ptr,
    Slice,
    String,
    Struct,
    UnsafePointer,
}

impl Kind {
    /// All kinds in `reflect` declaration order, starting at `Bool`. Used by
    /// the command to resolve the `-as` flag the same way Go does.
    pub const ORDERED: [Kind; 25] = [
        Kind::Bool,
        Kind::Int,
        Kind::Int8,
        Kind::Int16,
        Kind::Int32,
        Kind::Int64,
        Kind::Uint,
        Kind::Uint8,
        Kind::Uint16,
        Kind::Uint32,
        Kind::Uint64,
        Kind::Uintptr,
        Kind::Float32,
        Kind::Float64,
        Kind::Complex64,
        Kind::Complex128,
        Kind::Array,
        Kind::Chan,
        Kind::Func,
        Kind::Interface,
        Kind::Map,
        Kind::Ptr,
        Kind::Slice,
        Kind::String,
        Kind::Struct,
    ];

    pub fn name(self) -> &'static str {
        match self {
            Kind::Invalid => "invalid",
            Kind::Bool => "bool",
            Kind::Int => "int",
            Kind::Int8 => "int8",
            Kind::Int16 => "int16",
            Kind::Int32 => "int32",
            Kind::Int64 => "int64",
            Kind::Uint => "uint",
            Kind::Uint8 => "uint8",
            Kind::Uint16 => "uint16",
            Kind::Uint32 => "uint32",
            Kind::Uint64 => "uint64",
            Kind::Uintptr => "uintptr",
            Kind::Float32 => "float32",
            Kind::Float64 => "float64",
            Kind::Complex64 => "complex64",
            Kind::Complex128 => "complex128",
            Kind::Array => "array",
            Kind::Chan => "chan",
            Kind::Func => "func",
            Kind::Interface => "interface",
            Kind::Map => "map",
            Kind::Ptr => "ptr",
            Kind::Slice => "slice",
            Kind::String => "string",
            Kind::Struct => "struct",
            Kind::UnsafePointer => "unsafe.Pointer",
        }
    }
}

impl fmt::Display for Kind {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(self.name())
    }
}

/// The signature of a Go function type.
#[derive(Clone, Debug, PartialEq, Eq, Hash)]
pub struct FuncType {
    pub ins: Vec<Type>,
    pub outs: Vec<Type>,
    pub variadic: bool,
}

/// The types reachable from the expression language with a JSON environment.
#[derive(Clone, Debug, PartialEq, Eq, Hash)]
pub enum Type {
    /// `interface {}`
    Any,
    /// `error`
    Error,
    Bool,
    Int,
    Int8,
    Int16,
    Int32,
    Int64,
    Uint,
    Uint8,
    Uint16,
    Uint32,
    Uint64,
    Uintptr,
    Float32,
    Float64,
    Str,
    Slice(Arc<Type>),
    Arr(usize, Arc<Type>),
    Map(Arc<Type>, Arc<Type>),
    Ptr(Arc<Type>),
    Func(Arc<FuncType>),
    /// `struct {}`
    EmptyStruct,
    Time,
    Duration,
    Month,
    Weekday,
    Location,
}

impl Type {
    pub fn slice_of(elem: Type) -> Type {
        Type::Slice(Arc::new(elem))
    }

    pub fn map_of(key: Type, value: Type) -> Type {
        Type::Map(Arc::new(key), Arc::new(value))
    }

    pub fn ptr_to(elem: Type) -> Type {
        Type::Ptr(Arc::new(elem))
    }

    pub fn func(ins: Vec<Type>, outs: Vec<Type>) -> Type {
        Type::Func(Arc::new(FuncType {
            ins,
            outs,
            variadic: false,
        }))
    }

    pub fn variadic_func(ins: Vec<Type>, outs: Vec<Type>) -> Type {
        Type::Func(Arc::new(FuncType {
            ins,
            outs,
            variadic: true,
        }))
    }

    /// `[]interface {}`
    pub fn any_slice() -> Type {
        Type::slice_of(Type::Any)
    }

    /// `map[string]interface {}`
    pub fn string_any_map() -> Type {
        Type::map_of(Type::Str, Type::Any)
    }

    /// `[]uint8`
    pub fn byte_slice() -> Type {
        Type::slice_of(Type::Uint8)
    }

    pub fn kind(&self) -> Kind {
        match self {
            Type::Any | Type::Error => Kind::Interface,
            Type::Bool => Kind::Bool,
            Type::Int => Kind::Int,
            Type::Int8 => Kind::Int8,
            Type::Int16 => Kind::Int16,
            Type::Int32 => Kind::Int32,
            Type::Int64 | Type::Duration => Kind::Int64,
            Type::Uint => Kind::Uint,
            Type::Uint8 => Kind::Uint8,
            Type::Uint16 => Kind::Uint16,
            Type::Uint32 => Kind::Uint32,
            Type::Uint64 => Kind::Uint64,
            Type::Uintptr => Kind::Uintptr,
            Type::Float32 => Kind::Float32,
            Type::Float64 => Kind::Float64,
            Type::Str => Kind::String,
            Type::Slice(_) => Kind::Slice,
            Type::Arr(..) => Kind::Array,
            Type::Map(..) => Kind::Map,
            Type::Ptr(_) => Kind::Ptr,
            Type::Func(_) => Kind::Func,
            Type::EmptyStruct | Type::Time | Type::Location => Kind::Struct,
            Type::Month | Type::Weekday => Kind::Int,
        }
    }

    /// True for the builtin (predeclared) integer types only. Named integer
    /// types such as `time.Duration` are deliberately excluded, matching the
    /// `builtinInt` table of the Go implementation.
    pub fn is_builtin_integer(&self) -> bool {
        matches!(
            self,
            Type::Int
                | Type::Int8
                | Type::Int16
                | Type::Int32
                | Type::Int64
                | Type::Uint
                | Type::Uint8
                | Type::Uint16
                | Type::Uint32
                | Type::Uint64
                | Type::Uintptr
        )
    }

    pub fn is_builtin_float(&self) -> bool {
        matches!(self, Type::Float32 | Type::Float64)
    }

    pub fn elem(&self) -> Option<Type> {
        match self {
            Type::Slice(t) | Type::Arr(_, t) | Type::Ptr(t) => Some((**t).clone()),
            Type::Map(_, v) => Some((**v).clone()),
            _ => None,
        }
    }

    pub fn key(&self) -> Option<Type> {
        match self {
            Type::Map(k, _) => Some((**k).clone()),
            _ => None,
        }
    }

    pub fn func_type(&self) -> Option<&FuncType> {
        match self {
            Type::Func(f) => Some(f),
            _ => None,
        }
    }

    /// Drops pointer indirections, like `deref.Type`.
    pub fn deref(&self) -> Type {
        let mut t = self.clone();
        while let Type::Ptr(inner) = t {
            t = (*inner).clone();
        }
        t
    }

    /// Go assignability restricted to the types reachable here: a value is
    /// assignable to an identical type, and to the empty interface.
    pub fn assignable_to(&self, other: &Type) -> bool {
        if matches!(other, Type::Any) {
            return true;
        }
        if let Type::Error = other {
            // No concrete type in this subset implements `error`.
            return matches!(self, Type::Error);
        }
        self == other
    }

    /// The exported method set of the type, sorted by name as `reflect` does.
    pub fn methods(&self) -> &'static [Method] {
        match self {
            Type::Time => time_methods(),
            Type::Duration => duration_methods(),
            Type::Month => month_methods(),
            Type::Weekday => weekday_methods(),
            Type::Error => error_methods(),
            Type::Ptr(inner) if **inner == Type::Location => location_ptr_methods(),
            _ => &[],
        }
    }

    pub fn method_by_name(&self, name: &str) -> Option<&'static Method> {
        self.methods().iter().find(|m| m.name == name)
    }

    pub fn num_methods(&self) -> usize {
        self.methods().len()
    }
}

impl fmt::Display for Type {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Type::Any => f.write_str("interface {}"),
            Type::Error => f.write_str("error"),
            Type::Str => f.write_str("string"),
            Type::EmptyStruct => f.write_str("struct {}"),
            Type::Time => f.write_str("time.Time"),
            Type::Duration => f.write_str("time.Duration"),
            Type::Month => f.write_str("time.Month"),
            Type::Weekday => f.write_str("time.Weekday"),
            Type::Location => f.write_str("time.Location"),
            Type::Slice(t) => write!(f, "[]{t}"),
            Type::Arr(n, t) => write!(f, "[{n}]{t}"),
            Type::Map(k, v) => write!(f, "map[{k}]{v}"),
            Type::Ptr(t) => write!(f, "*{t}"),
            Type::Func(ft) => {
                f.write_str("func(")?;
                for (i, t) in ft.ins.iter().enumerate() {
                    if i > 0 {
                        f.write_str(", ")?;
                    }
                    if ft.variadic && i == ft.ins.len() - 1 {
                        match t {
                            Type::Slice(elem) => write!(f, "...{elem}")?,
                            other => write!(f, "...{other}")?,
                        }
                    } else {
                        write!(f, "{t}")?;
                    }
                }
                f.write_str(")")?;
                match ft.outs.len() {
                    0 => Ok(()),
                    1 => write!(f, " {}", ft.outs[0]),
                    _ => {
                        f.write_str(" (")?;
                        for (i, t) in ft.outs.iter().enumerate() {
                            if i > 0 {
                                f.write_str(", ")?;
                            }
                            write!(f, "{t}")?;
                        }
                        f.write_str(")")
                    }
                }
            }
            other => f.write_str(other.kind().name()),
        }
    }
}

/// One entry of a Go method set. `typ` is the method's function type including
/// the receiver as the first input, exactly like `reflect.Method.Type`.
#[derive(Debug)]
pub struct Method {
    pub name: &'static str,
    pub typ: Type,
}

fn method(name: &'static str, ins: Vec<Type>, outs: Vec<Type>) -> Method {
    Method {
        name,
        typ: Type::func(ins, outs),
    }
}

fn time_methods() -> &'static [Method] {
    static METHODS: OnceLock<Vec<Method>> = OnceLock::new();
    METHODS.get_or_init(|| {
        let t = Type::Time;
        let bytes = Type::byte_slice();
        vec![
            method("Add", vec![t.clone(), Type::Duration], vec![t.clone()]),
            method(
                "AddDate",
                vec![t.clone(), Type::Int, Type::Int, Type::Int],
                vec![t.clone()],
            ),
            method("After", vec![t.clone(), t.clone()], vec![Type::Bool]),
            method(
                "AppendBinary",
                vec![t.clone(), bytes.clone()],
                vec![bytes.clone(), Type::Error],
            ),
            method(
                "AppendFormat",
                vec![t.clone(), bytes.clone(), Type::Str],
                vec![bytes.clone()],
            ),
            method(
                "AppendText",
                vec![t.clone(), bytes.clone()],
                vec![bytes.clone(), Type::Error],
            ),
            method("Before", vec![t.clone(), t.clone()], vec![Type::Bool]),
            method(
                "Clock",
                vec![t.clone()],
                vec![Type::Int, Type::Int, Type::Int],
            ),
            method("Compare", vec![t.clone(), t.clone()], vec![Type::Int]),
            method(
                "Date",
                vec![t.clone()],
                vec![Type::Int, Type::Month, Type::Int],
            ),
            method("Day", vec![t.clone()], vec![Type::Int]),
            method("Equal", vec![t.clone(), t.clone()], vec![Type::Bool]),
            method("Format", vec![t.clone(), Type::Str], vec![Type::Str]),
            method("GoString", vec![t.clone()], vec![Type::Str]),
            method(
                "GobEncode",
                vec![t.clone()],
                vec![bytes.clone(), Type::Error],
            ),
            method("Hour", vec![t.clone()], vec![Type::Int]),
            method("ISOWeek", vec![t.clone()], vec![Type::Int, Type::Int]),
            method(
                "In",
                vec![t.clone(), Type::ptr_to(Type::Location)],
                vec![t.clone()],
            ),
            method("IsDST", vec![t.clone()], vec![Type::Bool]),
            method("IsZero", vec![t.clone()], vec![Type::Bool]),
            method("Local", vec![t.clone()], vec![t.clone()]),
            method(
                "Location",
                vec![t.clone()],
                vec![Type::ptr_to(Type::Location)],
            ),
            method(
                "MarshalBinary",
                vec![t.clone()],
                vec![bytes.clone(), Type::Error],
            ),
            method(
                "MarshalJSON",
                vec![t.clone()],
                vec![bytes.clone(), Type::Error],
            ),
            method(
                "MarshalText",
                vec![t.clone()],
                vec![bytes.clone(), Type::Error],
            ),
            method("Minute", vec![t.clone()], vec![Type::Int]),
            method("Month", vec![t.clone()], vec![Type::Month]),
            method("Nanosecond", vec![t.clone()], vec![Type::Int]),
            method("Round", vec![t.clone(), Type::Duration], vec![t.clone()]),
            method("Second", vec![t.clone()], vec![Type::Int]),
            method("String", vec![t.clone()], vec![Type::Str]),
            method("Sub", vec![t.clone(), t.clone()], vec![Type::Duration]),
            method("Truncate", vec![t.clone(), Type::Duration], vec![t.clone()]),
            method("UTC", vec![t.clone()], vec![t.clone()]),
            method("Unix", vec![t.clone()], vec![Type::Int64]),
            method("UnixMicro", vec![t.clone()], vec![Type::Int64]),
            method("UnixMilli", vec![t.clone()], vec![Type::Int64]),
            method("UnixNano", vec![t.clone()], vec![Type::Int64]),
            method("Weekday", vec![t.clone()], vec![Type::Weekday]),
            method("Year", vec![t.clone()], vec![Type::Int]),
            method("YearDay", vec![t.clone()], vec![Type::Int]),
            method("Zone", vec![t.clone()], vec![Type::Str, Type::Int]),
            method("ZoneBounds", vec![t.clone()], vec![t.clone(), t.clone()]),
        ]
    })
}

fn duration_methods() -> &'static [Method] {
    static METHODS: OnceLock<Vec<Method>> = OnceLock::new();
    METHODS.get_or_init(|| {
        let d = Type::Duration;
        vec![
            method("Abs", vec![d.clone()], vec![d.clone()]),
            method("Hours", vec![d.clone()], vec![Type::Float64]),
            method("Microseconds", vec![d.clone()], vec![Type::Int64]),
            method("Milliseconds", vec![d.clone()], vec![Type::Int64]),
            method("Minutes", vec![d.clone()], vec![Type::Float64]),
            method("Nanoseconds", vec![d.clone()], vec![Type::Int64]),
            method("Round", vec![d.clone(), d.clone()], vec![d.clone()]),
            method("Seconds", vec![d.clone()], vec![Type::Float64]),
            method("String", vec![d.clone()], vec![Type::Str]),
            method("Truncate", vec![d.clone(), d.clone()], vec![d.clone()]),
        ]
    })
}

fn month_methods() -> &'static [Method] {
    static METHODS: OnceLock<Vec<Method>> = OnceLock::new();
    METHODS.get_or_init(|| vec![method("String", vec![Type::Month], vec![Type::Str])])
}

fn weekday_methods() -> &'static [Method] {
    static METHODS: OnceLock<Vec<Method>> = OnceLock::new();
    METHODS.get_or_init(|| vec![method("String", vec![Type::Weekday], vec![Type::Str])])
}

fn location_ptr_methods() -> &'static [Method] {
    static METHODS: OnceLock<Vec<Method>> = OnceLock::new();
    METHODS.get_or_init(|| {
        vec![method(
            "String",
            vec![Type::ptr_to(Type::Location)],
            vec![Type::Str],
        )]
    })
}

fn error_methods() -> &'static [Method] {
    static METHODS: OnceLock<Vec<Method>> = OnceLock::new();
    METHODS.get_or_init(|| vec![method("Error", vec![Type::Error], vec![Type::Str])])
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn type_names_match_go() {
        assert_eq!(Type::Any.to_string(), "interface {}");
        assert_eq!(Type::any_slice().to_string(), "[]interface {}");
        assert_eq!(
            Type::string_any_map().to_string(),
            "map[string]interface {}"
        );
        assert_eq!(Type::byte_slice().to_string(), "[]uint8");
        assert_eq!(Type::ptr_to(Type::Location).to_string(), "*time.Location");
        assert_eq!(
            Type::map_of(Type::Any, Type::any_slice()).to_string(),
            "map[interface {}][]interface {}"
        );
        assert_eq!(
            Type::func(vec![Type::Any], vec![Type::Bool]).to_string(),
            "func(interface {}) bool"
        );
        assert_eq!(
            Type::func(vec![Type::Str], vec![Type::Duration, Type::Error]).to_string(),
            "func(string) (time.Duration, error)"
        );
        assert_eq!(
            Type::variadic_func(vec![Type::any_slice()], vec![Type::Any]).to_string(),
            "func(...interface {}) interface {}"
        );
        assert_eq!(
            Type::Arr(2, Arc::new(Type::Any)).to_string(),
            "[2]interface {}"
        );
    }

    #[test]
    fn duration_is_not_a_builtin_integer() {
        assert_eq!(Type::Duration.kind(), Kind::Int64);
        assert!(!Type::Duration.is_builtin_integer());
        assert!(Type::Int64.is_builtin_integer());
    }
}
